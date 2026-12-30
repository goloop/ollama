package ollama

import (
	"testing"

	"github.com/goloop/ai"
)

// ToolNone forbids tool calls, so the tools must not be offered to the
// model at all: Ollama's /api/chat has no tool_choice field to carry the
// instruction, and a model offered tools may call one.
func TestToolNoneOmitsTools(t *testing.T) {
	req := &ai.Request{
		Model:      "m",
		Messages:   []ai.Message{ai.UserText("hi")},
		Tools:      []ai.Tool{{Name: "clock", Description: "tell the time"}},
		ToolChoice: ai.ToolNone,
	}
	cr, err := (&Client{}).chatRequest(req, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(cr.Tools) != 0 {
		t.Fatalf("ToolNone sent %d tools, want none: %+v", len(cr.Tools), cr.Tools)
	}
}

// The other choices keep offering the tools as before.
func TestToolAutoAndRequiredKeepTools(t *testing.T) {
	for _, choice := range []ai.ToolChoice{ai.ToolAuto, ai.ToolRequired} {
		req := &ai.Request{
			Model:      "m",
			Messages:   []ai.Message{ai.UserText("hi")},
			Tools:      []ai.Tool{{Name: "clock"}},
			ToolChoice: choice,
		}
		cr, err := (&Client{}).chatRequest(req, false)
		if err != nil {
			t.Fatal(err)
		}
		if len(cr.Tools) != 1 || cr.Tools[0].Function.Name != "clock" {
			t.Fatalf("choice %v: tools = %+v, want the clock tool", choice, cr.Tools)
		}
	}
}
