//go:build integration

// Package integration runs the server in-process and calls every tool over a
// real Streamable HTTP client. Point it at the real dependencies the tools
// wrap (a sandbox API, a pinned CLI, a compose service), never at fakes.
//
// Run with: task test:integration
package integration

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/extensions/skills"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/philosowaffle/go-mcp-template/internal/server"
)

func ctx(t *testing.T) context.Context {
	t.Helper()
	c, cancel := context.WithTimeout(context.Background(), time.Minute)
	t.Cleanup(cancel)
	return c
}

// mcpSession serves server.New over Streamable HTTP, as main does, and
// connects a client to it.
func mcpSession(t *testing.T) *mcp.ClientSession {
	t.Helper()
	return mcpSessionWith(t, nil)
}

// mcpSessionWith is mcpSession with client options, e.g. an elicitation
// handler.
func mcpSessionWith(t *testing.T, opts *mcp.ClientOptions) *mcp.ClientSession {
	t.Helper()
	srv := server.New()
	h := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return srv }, &mcp.StreamableHTTPOptions{Stateless: true})
	ts := httptest.NewServer(h)
	t.Cleanup(ts.Close)
	client := mcp.NewClient(&mcp.Implementation{Name: "integration", Version: "0"}, opts)
	if err := skills.AddMethods(client); err != nil {
		t.Fatal(err)
	}
	cs, err := client.Connect(ctx(t), &mcp.StreamableClientTransport{Endpoint: ts.URL}, nil)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return cs
}

// TestMCPTools calls every tool once. It fails for any tool without a case,
// so a new tool can't skip integration coverage.
func TestMCPTools(t *testing.T) {
	cs := mcpSession(t)

	res, err := cs.ListTools(ctx(t), nil)
	if err != nil {
		t.Fatal(err)
	}

	cases := map[string]map[string]any{
		"echo":         {"text": "integration"},
		"confirm_echo": {"text": "integration"},
	}
	for _, tool := range res.Tools {
		if _, ok := cases[tool.Name]; !ok {
			t.Errorf("no TestMCPTools case for %s", tool.Name)
		}
	}

	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			out, err := cs.CallTool(ctx(t), &mcp.CallToolParams{Name: name, Arguments: args})
			if err != nil {
				t.Fatalf("CallTool: %v", err)
			}
			if out.IsError {
				t.Fatalf("tool error: %+v", out.Content)
			}
		})
	}
}

// TestMCPSkills lists every skill over Streamable HTTP and reads each file,
// checking it against the skill's manifest.
func TestMCPSkills(t *testing.T) {
	cs := mcpSession(t)
	n := 0
	for entry, err := range skills.List(ctx(t), cs, nil, nil) {
		if err != nil {
			t.Fatal(err)
		}
		n++
		manifest, _ := entry.Resources.List()
		for _, r := range manifest {
			read, err := cs.ReadResource(ctx(t), &mcp.ReadResourceParams{URI: r.URI})
			if err != nil {
				t.Fatalf("resources/read %s: %v", r.URI, err)
			}
			data := []byte(read.Contents[0].Text)
			if read.Contents[0].Blob != nil {
				data = read.Contents[0].Blob
			}
			verify := skills.VerifyResource(entry, r.URI, data)
			if r.URI == entry.URI {
				verify = skills.VerifySkillMD(entry, data)
			}
			if verify != nil {
				t.Errorf("%s: %v", r.URI, verify)
			}
		}
	}
	if n == 0 {
		t.Error("no skills served")
	}
}

// TestMCPElicitation confirms through the stateless Streamable HTTP server,
// as main serves it: the question travels in the tool result and the answer in
// the retried call, with no callback from server to client.
func TestMCPElicitation(t *testing.T) {
	asked := 0
	cs := mcpSessionWith(t, &mcp.ClientOptions{
		ElicitationHandler: func(context.Context, *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
			asked++
			return &mcp.ElicitResult{Action: "accept"}, nil
		},
	})
	res, err := cs.CallTool(ctx(t), &mcp.CallToolParams{Name: "confirm_echo", Arguments: map[string]any{"text": "integration"}})
	if err != nil {
		t.Fatal(err)
	}
	status, _ := res.StructuredContent.(map[string]any)["status"].(string)
	if res.IsError || status != "confirmed" || asked != 1 {
		t.Errorf("status = %q (error %v), asked %d times; want confirmed after one question", status, res.IsError, asked)
	}
}
