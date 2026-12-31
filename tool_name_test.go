package ollama

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"testing"

	"github.com/goloop/ai"
)

// A tool result names the tool it answers, found through the call that asked
// for it, and a call without arguments carries an empty object both ways.
func TestToolResultsNameTheirTool(t *testing.T) {
	var sent ChatRequest
	c, done := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(body, &sent); err != nil {
			t.Error(err)
		}
		io.WriteString(w, `{"model":"m","message":{"role":"assistant","content":"","tool_calls":[{"function":{"name":"now"}}]},"done":true}`)
	})
	defer done()

	resp, err := c.Generate(context.Background(), &ai.Request{
		Model: "m",
		Messages: []ai.Message{
			ai.UserText("weather and time"),
			{Role: ai.RoleAssistant, Parts: []ai.Part{
				ai.ToolUse{ID: "weather", Name: "weather", Input: json.RawMessage(`{"city":"Kyiv"}`)},
				ai.ToolUse{ID: "call_7", Name: "clock"},
			}},
			{Role: ai.RoleTool, Parts: []ai.Part{
				ai.ToolResult{ID: "weather", Content: "sunny"},
				ai.ToolResult{ID: "call_7", Content: "noon"},
				ai.ToolResult{ID: "unknown", Content: "?"},
			}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	if len(sent.Messages) != 5 {
		t.Fatalf("%d messages sent", len(sent.Messages))
	}
	if got := string(sent.Messages[1].ToolCalls[1].Function.Arguments); got != "{}" {
		t.Errorf("arguments of a call without any: %s", got)
	}
	for i, want := range []string{"weather", "clock", ""} {
		if m := sent.Messages[2+i]; m.Role != "tool" || m.ToolName != want {
			t.Errorf("result %d: role %q, tool %q, want %q", i, m.Role, m.ToolName, want)
		}
	}
	calls := resp.ToolCalls()
	if len(calls) != 1 || string(calls[0].Input) != "{}" {
		t.Fatalf("calls: %+v", calls)
	}
}

// Two calls of one function in a reply need IDs of their own, and both results
// still go back under the function's name.
func TestRepeatedCallsHaveDistinctIDs(t *testing.T) {
	call := ToolCall{Function: ToolCallFunction{Name: "weather"}}
	resp := ollamaToResponse(&ChatResponse{
		Message: Message{ToolCalls: []ToolCall{call, call}},
	}, nil)
	calls := resp.ToolCalls()
	if len(calls) != 2 || calls[0].ID != "weather" || calls[1].ID != "weather-2" {
		t.Fatalf("calls = %+v", calls)
	}
	msgs := ollamaMessages(&ai.Request{Messages: []ai.Message{
		{Role: ai.RoleAssistant, Parts: resp.Parts},
		{Role: ai.RoleTool, Parts: []ai.Part{ai.ToolResult{ID: "weather-2", Content: "rain"}}},
	}})
	if got := msgs[len(msgs)-1].ToolName; got != "weather" {
		t.Errorf("ToolName = %q", got)
	}
}

// An image the server would never see is refused, not left out.
func TestImageByURLIsRefused(t *testing.T) {
	_, err := New("").Generate(context.Background(), &ai.Request{Model: "m",
		Messages: []ai.Message{{Role: ai.RoleUser, Parts: []ai.Part{
			ai.Text{Text: "what is this?"}, ai.Image{URL: "https://example.org/a.png"},
		}}}})
	if !errors.Is(err, ErrImageURL) {
		t.Errorf("err = %v, want ErrImageURL", err)
	}
}
