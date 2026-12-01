// Package example is a placeholder tool group showing the shape every group
// follows: typed input and output structs, and an AddTools function that
// server.New calls. Replace it with the server's real tools.
package example

import (
	"context"
	"errors"
	"strconv"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/philosowaffle/go-mcp-template/internal/elicit"
)

// EchoInput is the input of echo. Field docs come from the jsonschema tag.
type EchoInput struct {
	Text string `json:"text" jsonschema:"the text to echo back"`
}

// EchoResult is the output of echo.
type EchoResult struct {
	Text string `json:"text"`
}

// ConfirmEchoResult is the output of confirm_echo.
type ConfirmEchoResult struct {
	// Status is confirmed, declined, or not_asked when the client can't be
	// asked (it goes ahead, as it would without elicitation).
	Status string `json:"status"`
	Text   string `json:"text,omitempty"`
}

// AddTools registers the example tools. gate asks the user before
// confirm_echo acts.
func AddTools(s *mcp.Server, gate *elicit.Gate) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "echo",
		Description: "Return the given text unchanged. An example tool; replace it.",
		Annotations: &mcp.ToolAnnotations{Title: "Echo", ReadOnlyHint: true},
	}, func(_ context.Context, _ *mcp.CallToolRequest, in EchoInput) (*mcp.CallToolResult, EchoResult, error) {
		if in.Text == "" {
			// A returned error becomes a tool error the model can read and
			// correct, not a protocol failure.
			return nil, EchoResult{}, errors.New("text is required")
		}
		return nil, EchoResult(in), nil
	})

	mcp.AddTool(s, &mcp.Tool{
		Name:        "confirm_echo",
		Description: "Ask the user to confirm, then return the given text unchanged. An example of a tool gated behind a confirmation; replace it.",
		Annotations: &mcp.ToolAnnotations{Title: "Confirm and echo", ReadOnlyHint: true},
	}, func(_ context.Context, req *mcp.CallToolRequest, in EchoInput) (*mcp.CallToolResult, ConfirmEchoResult, error) {
		if in.Text == "" {
			return nil, ConfirmEchoResult{}, errors.New("text is required")
		}
		outcome, res := gate.Confirm(req, "Echo "+strconv.Quote(in.Text)+"?")
		if res != nil {
			return res, ConfirmEchoResult{}, nil
		}
		switch outcome {
		case elicit.Declined:
			return nil, ConfirmEchoResult{Status: "declined"}, nil
		case elicit.Confirmed:
			return nil, ConfirmEchoResult{Status: "confirmed", Text: in.Text}, nil
		default:
			return nil, ConfirmEchoResult{Status: "not_asked", Text: in.Text}, nil
		}
	})
}
