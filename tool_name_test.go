package ollama

import (
	"context"
	"encoding/json"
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
