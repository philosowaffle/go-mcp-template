package server

import (
	"context"
	"encoding/json"
	"sort"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/extensions/skills"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// newSession connects an MCP client to New() over the SDK's in-memory
// transport. Give New the fakes its tools need here (a fake API, a fake CLI)
// rather than mocking the tools.
func newSession(t *testing.T) *mcp.ClientSession {
	t.Helper()
	return newSessionWith(t, nil)
}

// newSessionWith connects a client with opts, e.g. an elicitation handler.
func newSessionWith(t *testing.T, opts *mcp.ClientOptions) *mcp.ClientSession {
	t.Helper()
	ctx := context.Background()

	clientT, serverT := mcp.NewInMemoryTransports()
	ss, err := New().Connect(ctx, serverT, nil)
	if err != nil {
		t.Fatalf("server connect: %v", err)
	}
	t.Cleanup(func() { _ = ss.Close() })

	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0"}, opts)
	if err := skills.AddMethods(client); err != nil {
		t.Fatal(err)
	}
	cs, err := client.Connect(ctx, clientT, nil)
	if err != nil {
		t.Fatalf("client connect: %v", err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return cs
}

// call invokes a tool and decodes its structured output into out. It returns
// the tool's error text, or "" on success.
func call(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any, out any) string {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	if res.IsError {
		if len(res.Content) > 0 {
			if tc, ok := res.Content[0].(*mcp.TextContent); ok {
				return tc.Text
			}
		}
		return "tool error"
	}
	if out != nil {
		b, err := json.Marshal(res.StructuredContent)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(b, out); err != nil {
			t.Fatalf("%s: decode %s: %v", name, b, err)
		}
	}
	return ""
}

// TestListTools pins the registered tool set. Add each new tool here.
func TestListTools(t *testing.T) {
	cs := newSession(t)
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, tool := range res.Tools {
		got = append(got, tool.Name)
		if tool.Description == "" {
			t.Errorf("%s has no description", tool.Name)
		}
	}
	sort.Strings(got)
	want := []string{"confirm_echo", "echo"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("tools = %v, want %v", got, want)
	}
}

// TestListSkills pins the served skills and checks every file of each against
// its manifest, the way a client verifies what it reads. Add each new skill
// here.
func TestListSkills(t *testing.T) {
	cs := newSession(t)
	ctx := context.Background()

	caps := cs.InitializeResult().Capabilities
	if _, ok := caps.Extensions[skills.ExtensionID]; !ok || caps.Resources == nil {
		t.Fatalf("capabilities = %+v, want %s with resources", caps, skills.ExtensionID)
	}

	var got []string
	for entry, err := range skills.List(ctx, cs, nil, nil) {
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, entry.Frontmatter.Name())
		res, err := skills.Get(ctx, cs, &skills.GetSkillParams{URI: entry.URI})
		if err != nil {
			t.Fatalf("skills/get %s: %v", entry.URI, err)
		}
		manifest, _ := res.Skill.Resources.List()
		for _, r := range manifest {
			read, err := cs.ReadResource(ctx, &mcp.ReadResourceParams{URI: r.URI})
			if err != nil {
				t.Fatalf("resources/read %s: %v", r.URI, err)
			}
			data := []byte(read.Contents[0].Text)
			if read.Contents[0].Blob != nil {
				data = read.Contents[0].Blob
			}
			verify := skills.VerifyResource(res.Skill, r.URI, data)
			if r.URI == entry.URI {
				verify = skills.VerifySkillMD(res.Skill, data)
			}
			if verify != nil {
				t.Errorf("%s: %v", r.URI, verify)
			}
		}
	}
	sort.Strings(got)
	want := []string{"echo-text"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("skills = %v, want %v", got, want)
	}

	if _, err := skills.Get(ctx, cs, &skills.GetSkillParams{URI: "skill://missing/SKILL.md"}); err == nil {
		t.Error("skills/get of an unknown skill succeeded")
	}
	if _, err := cs.ReadResource(ctx, &mcp.ReadResourceParams{URI: "skill://echo-text/missing.md"}); err == nil {
		t.Error("resources/read of an unknown skill file succeeded")
	}
}

func TestServerInfo(t *testing.T) {
	cs := newSession(t)
	info := cs.InitializeResult().ServerInfo
	if info.Name != Name || info.Version != Version {
		t.Errorf("serverInfo = %+v, want %s %s", info, Name, Version)
	}
}

func TestEcho(t *testing.T) {
	cs := newSession(t)
	tests := []struct {
		name    string
		args    map[string]any
		want    string
		wantErr string
	}{
		{"echoes text", map[string]any{"text": "hello"}, "hello", ""},
		{"empty text is a tool error", map[string]any{"text": ""}, "", "text is required"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out struct {
				Text string `json:"text"`
			}
			errText := call(t, cs, "echo", tt.args, &out)
			if tt.wantErr != "" {
				if !strings.Contains(errText, tt.wantErr) {
					t.Fatalf("error = %q, want %q", errText, tt.wantErr)
				}
				return
			}
			if errText != "" {
				t.Fatalf("error: %s", errText)
			}
			if out.Text != tt.want {
				t.Errorf("text = %q, want %q", out.Text, tt.want)
			}
		})
	}
}

// TestConfirmEcho_ConfirmDeclineFallback covers the elicitation example: the
// user confirms, declines, or can't be asked (the tool goes ahead as it would
// without elicitation).
func TestConfirmEcho_ConfirmDeclineFallback(t *testing.T) {
	answer := func(action string) *mcp.ClientOptions {
		return &mcp.ClientOptions{
			ElicitationHandler: func(context.Context, *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
				return &mcp.ElicitResult{Action: action}, nil
			},
		}
	}
	tests := []struct {
		name       string
		opts       *mcp.ClientOptions
		wantStatus string
		wantText   string
	}{
		{"confirm", answer("accept"), "confirmed", "hello"},
		{"decline", answer("decline"), "declined", ""},
		{"no elicitation", nil, "not_asked", "hello"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cs := newSessionWith(t, tt.opts)
			var out struct {
				Status string `json:"status"`
				Text   string `json:"text"`
			}
			if errText := call(t, cs, "confirm_echo", map[string]any{"text": "hello"}, &out); errText != "" {
				t.Fatalf("tool error: %s", errText)
			}
			if out.Status != tt.wantStatus || out.Text != tt.wantText {
				t.Errorf("got %+v, want status %q text %q", out, tt.wantStatus, tt.wantText)
			}
		})
	}
}
