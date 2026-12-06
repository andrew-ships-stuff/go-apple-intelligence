package fm

// Integration tests exercise the full stack against the real on-device
// model. They skip automatically when Apple Intelligence is unavailable
// (e.g. on CI runners), so `go test ./...` stays green everywhere.
//
// Note: Apple rate-limits Foundation Model calls from CLI processes; keep
// the number of model calls here small.

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// integrationTimeout bounds a single model call so a stuck generation can
// not hang the suite forever.
const integrationTimeout = 2 * time.Minute

func newIntegrationSession(t *testing.T, opts SessionOptions) *Session {
	t.Helper()
	ok, err := DefaultModel().IsAvailable()
	if !ok {
		t.Skipf("Apple Intelligence unavailable (%v); skipping integration test", err)
	}
	s, err := NewSession(opts)
	if err != nil {
		t.Fatalf("NewSession: %v", err)
	}
	return s
}

func TestIntegrationRespond(t *testing.T) {
	s := newIntegrationSession(t, SessionOptions{
		Instructions: "Answer in one short sentence.",
	})
	ctx, cancel := context.WithTimeout(context.Background(), integrationTimeout)
	defer cancel()

	const prompt = "Remember the codeword 'purple-dinosaur'. Reply with OK."
	resp, err := s.Respond(ctx, prompt)
	if err != nil {
		t.Fatalf("Respond: %v", err)
	}
	if strings.TrimSpace(resp) == "" {
		t.Fatal("Respond returned an empty response")
	}
	t.Logf("response: %s", resp)

	// Multi-turn: the session must retain history.
	resp2, err := s.Respond(ctx, "What is the codeword I asked you to remember?")
	if err != nil {
		t.Fatalf("second Respond: %v", err)
	}
	if !strings.Contains(strings.ToLower(resp2), "purple-dinosaur") {
		t.Errorf("second response does not recall the codeword: %q", resp2)
	}

	tr, err := s.TranscriptJSON()
	if err != nil {
		t.Fatalf("TranscriptJSON: %v", err)
	}
	if !strings.Contains(tr, "purple-dinosaur") {
		t.Errorf("transcript does not contain the prompt: %s", tr)
	}

	if err := s.Reset(); err != nil {
		t.Fatalf("Reset: %v", err)
	}
	tr2, err := s.TranscriptJSON()
	if err != nil {
		t.Fatalf("TranscriptJSON after Reset: %v", err)
	}
	if strings.Contains(tr2, "purple-dinosaur") {
		t.Errorf("transcript still contains history after Reset: %s", tr2)
	}
}

func TestIntegrationStream(t *testing.T) {
	s := newIntegrationSession(t, SessionOptions{
		Instructions: "Answer concisely.",
	})
	ctx, cancel := context.WithTimeout(context.Background(), integrationTimeout)
	defer cancel()

	var chunks int
	var got strings.Builder
	err := s.StreamResponse(ctx, "Write one sentence about the sea.", func(partial string, done bool) {
		if done {
			return
		}
		chunks++
		got.WriteString(partial)
	})
	if err != nil {
		t.Fatalf("StreamResponse: %v", err)
	}
	if chunks == 0 || got.Len() == 0 {
		t.Fatalf("stream produced nothing (chunks=%d, bytes=%d)", chunks, got.Len())
	}
	t.Logf("streamed %d chunks: %q", chunks, got.String())
}

func TestIntegrationStructured(t *testing.T) {
	s := newIntegrationSession(t, SessionOptions{})
	ctx, cancel := context.WithTimeout(context.Background(), integrationTimeout)
	defer cancel()

	schema := NewSchema("Person", "A fictional person").
		AddField("name", "first name", "string", false).
		AddField("age", "age in years", "integer", false)

	gc, err := s.RespondStructured(ctx, "Describe a fictional person.", schema)
	if err != nil {
		t.Fatalf("RespondStructured: %v", err)
	}
	if !gc.IsComplete() {
		t.Error("generated content is not marked complete")
	}
	name, err := gc.Get("name")
	if err != nil {
		t.Errorf(`Get("name"): %v`, err)
	} else if strings.TrimSpace(name) == "" {
		t.Error(`Get("name") returned an empty value`)
	}
	raw := gc.JSON()
	if !json.Valid([]byte(raw)) {
		t.Errorf("generated content JSON is not valid: %s", raw)
	}
	t.Logf("structured output: %s", raw)
}

func TestIntegrationToolCalling(t *testing.T) {
	argsCh := make(chan string, 4)
	weather := NewTool(
		"get_weather",
		"Returns the current weather for a city",
		NewSchema("WeatherParams", "").AddField("city", "the city to look up", "string", false),
		func(argsJSON string) string {
			argsCh <- argsJSON
			return `{"temp_f": 72, "condition": "sunny"}`
		},
	)
	s := newIntegrationSession(t, SessionOptions{Tools: []*Tool{weather}})
	ctx, cancel := context.WithTimeout(context.Background(), integrationTimeout)
	defer cancel()

	resp, err := s.Respond(ctx, "What is the weather in San Francisco? You must use the get_weather tool.")
	if err != nil {
		t.Fatalf("Respond: %v", err)
	}
	t.Logf("response: %s", resp)

	select {
	case args := <-argsCh:
		if !strings.Contains(strings.ToLower(args), "san francisco") {
			t.Errorf("tool args do not mention the requested city: %s", args)
		}
	case <-time.After(10 * time.Second):
		t.Error("tool handler was never invoked")
	}
}
