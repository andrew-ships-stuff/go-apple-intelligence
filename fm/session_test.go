package fm

import (
	"errors"
	"fmt"
	"testing"
)

func TestNewTool(t *testing.T) {
	params := NewSchema("Params", "").AddField("city", "city name", "string", false)
	tool := NewTool("get_weather", "Returns current weather", params,
		func(argsJSON string) string { return "{}" })

	if tool.Name != "get_weather" {
		t.Errorf("Name = %q", tool.Name)
	}
	if tool.Description != "Returns current weather" {
		t.Errorf("Description = %q", tool.Description)
	}
	if tool.Params != params {
		t.Error("Params not wired through")
	}
	if tool.Handler == nil {
		t.Fatal("Handler is nil")
	}
	if got := tool.Handler(`{"city":"SF"}`); got != "{}" {
		t.Errorf("Handler(%q) = %q", `{"city":"SF"}`, got)
	}
}

func TestNewSessionTooManyTools(t *testing.T) {
	// Validation happens before any C calls, so this works even when the
	// model is unavailable.
	var tools []*Tool
	for i := range 9 {
		tools = append(tools, NewTool(
			fmt.Sprintf("tool_%d", i),
			"does nothing",
			NewSchema("Params", "").AddField("arg", "an argument", "string", false),
			func(argsJSON string) string { return "{}" },
		))
	}
	_, err := NewSession(SessionOptions{Tools: tools})
	if !errors.Is(err, ErrTooManyTools) {
		t.Fatalf("NewSession with 9 tools: got err %v, want ErrTooManyTools", err)
	}
}

func TestNewSessionUnavailable(t *testing.T) {
	if ok, _ := DefaultModel().IsAvailable(); ok {
		t.Skip("model available; session creation is covered by integration tests")
	}
	_, err := NewSession(SessionOptions{})
	if err == nil {
		t.Fatal("NewSession succeeded with the model unavailable, want an error")
	}
	t.Logf("NewSession correctly failed: %v", err)
}
