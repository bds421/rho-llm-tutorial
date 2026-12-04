package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/bds421/rho-llm"
)

// The fakes below stand in for a model behind two wires. Their "model" is
// scripted from the last message: a user prompt calls find_tools with the
// prompt as query; a search result calls the first tool it names (by
// tool_reference on Anthropic, by "Loaded tools:" text elsewhere); any other
// tool result ends the turn with "answer: <result>". Each fake checks what
// the real API checks and records every request body.

// scriptedInput is the input the fake model sends to a found tool.
var scriptedInput = map[string]any{
	"currency_convert": map[string]any{"amount": 250.0, "from": "USD", "to": "EUR"},
	"jira_search":      map[string]any{"query": "status = open"},
	"weather_current":  map[string]any{"city": "Vienna"},
}

type fakeServer struct {
	t      *testing.T
	srv    *httptest.Server
	mu     sync.Mutex
	bodies []map[string]any
	raw    []string
	// alwaysSearch makes the model call find_tools forever (round limit).
	alwaysSearch bool
}

func (f *fakeServer) record(r *http.Request) (map[string]any, bool) {
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, false
	}
	var body map[string]any
	if json.Unmarshal(raw, &body) != nil {
		return nil, false
	}
	f.mu.Lock()
	f.bodies = append(f.bodies, body)
	f.raw = append(f.raw, string(raw))
	f.mu.Unlock()
	return body, true
}

func (f *fakeServer) requests() ([]map[string]any, []string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]map[string]any(nil), f.bodies...), append([]string(nil), f.raw...)
}

func (f *fakeServer) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.bodies)
}

func list(v any) []any          { l, _ := v.([]any); return l }
func dict(v any) map[string]any { m, _ := v.(map[string]any); return m }
func text(v any) string         { s, _ := v.(string); return s }

func apiError(w http.ResponseWriter, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	fmt.Fprintf(w, `{"type":"error","error":{"type":"invalid_request_error","message":%q}}`, msg)
}

// ---- Anthropic Messages API ----

func newFakeAnthropic(t *testing.T) *fakeServer {
	t.Helper()
	f := &fakeServer{t: t}
	f.srv = httptest.NewServer(http.HandlerFunc(f.serveAnthropic))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeServer) anthropicClient(t *testing.T) (llm.Client, llm.Config) {
	t.Helper()
	cfg := llm.Config{Provider: "anthropic", Model: model, APIKey: "test-key-not-real", BaseURL: f.srv.URL, MaxTokens: 512, DisableRetries: true}
	c, err := llm.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return c, cfg
}

func (f *fakeServer) serveAnthropic(w http.ResponseWriter, r *http.Request) {
	body, ok := f.record(r)
	if !ok {
		apiError(w, "invalid JSON")
		return
	}
	// What the API checks: a deferred tool carries no cache_control, one tool
	// is not deferred, a tool_reference names a deferred tool of this request.
	deferred := map[string]bool{}
	notDeferred := 0
	for _, tv := range list(body["tools"]) {
		tool := dict(tv)
		if tool["defer_loading"] == true {
			if tool["cache_control"] != nil {
				apiError(w, "a deferred tool cannot have cache_control")
				return
			}
			deferred[text(tool["name"])] = true
		} else {
			notDeferred++
		}
	}
	if len(deferred) > 0 && notDeferred == 0 {
		apiError(w, "at least one tool must not be deferred")
		return
	}
	msgs := list(body["messages"])
	var refs []string
	var resultText string
	for i, mv := range msgs {
		for _, bv := range list(dict(mv)["content"]) {
			block := dict(bv)
			if block["type"] != "tool_result" {
				continue
			}
			for _, cv := range list(block["content"]) {
				c := dict(cv)
				switch c["type"] {
				case "tool_reference":
					name := text(c["tool_name"])
					if !deferred[name] {
						apiError(w, fmt.Sprintf("tool_reference %q is not a deferred tool", name))
						return
					}
					if i == len(msgs)-1 {
						refs = append(refs, name)
					}
				case "text":
					if i == len(msgs)-1 {
						resultText += text(c["text"])
					}
				}
			}
			if s, ok := block["content"].(string); ok && i == len(msgs)-1 {
				resultText += s
			}
		}
	}
	n := f.count()
	switch {
	case f.alwaysSearch || len(msgs) == 1:
		prompt := text(dict(msgs[0])["content"])
		if prompt == "" {
			prompt = text(dict(list(dict(msgs[0])["content"])[0])["text"])
		}
		anthropicToolUse(w, n, searchToolName, map[string]any{"query": prompt})
	case len(refs) > 0:
		anthropicToolUse(w, n, refs[0], scriptedInput[refs[0]])
	default:
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"id":"msg_%d","type":"message","role":"assistant","model":%q,"content":[{"type":"text","text":%q}],"stop_reason":"end_turn","usage":{"input_tokens":20,"output_tokens":5}}`,
			n, model, "answer: "+resultText)
	}
}

func anthropicToolUse(w http.ResponseWriter, n int, name string, input any) {
	in, _ := json.Marshal(input)
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"id":"msg_%d","type":"message","role":"assistant","model":%q,"content":[{"type":"tool_use","id":"tu_%d","name":%q,"input":%s}],"stop_reason":"tool_use","usage":{"input_tokens":20,"output_tokens":5}}`,
		n, model, n, name, in)
}

// ---- OpenAI-compatible chat completions (no tool search) ----

func newFakeCompat(t *testing.T) *fakeServer {
	t.Helper()
	f := &fakeServer{t: t}
	f.srv = httptest.NewServer(http.HandlerFunc(f.serveCompat))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeServer) compatClient(t *testing.T) (llm.Client, llm.Config) {
	t.Helper()
	cfg := llm.Config{Provider: "deepseek", Model: llm.GetDefaultModel("deepseek"), APIKey: "test-key-not-real", BaseURL: f.srv.URL, MaxTokens: 512, DisableRetries: true}
	c, err := llm.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return c, cfg
}

func (f *fakeServer) serveCompat(w http.ResponseWriter, r *http.Request) {
	if !strings.HasSuffix(r.URL.Path, "/chat/completions") {
		http.NotFound(w, r)
		return
	}
	body, ok := f.record(r)
	if !ok {
		apiError(w, "invalid JSON")
		return
	}
	defined := map[string]bool{}
	for _, tv := range list(body["tools"]) {
		defined[text(dict(dict(tv)["function"])["name"])] = true
	}
	msgs := list(body["messages"])
	last := dict(msgs[len(msgs)-1])
	n := f.count()
	content := text(last["content"])
	switch {
	case last["role"] == "user" || f.alwaysSearch:
		compatToolCall(w, n, searchToolName, map[string]any{"query": text(dict(msgs[len(msgs)-1])["content"])})
	case strings.HasPrefix(content, "Loaded tools: "):
		name := strings.TrimSuffix(strings.SplitN(strings.TrimPrefix(content, "Loaded tools: "), ",", 2)[0], ". Call them directly.")
		if !defined[name] {
			apiError(w, fmt.Sprintf("the model called %q, which is not in tools", name))
			return
		}
		compatToolCall(w, n, name, scriptedInput[name])
	default:
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"id":"c%d","object":"chat.completion","model":"m","choices":[{"index":0,"message":{"role":"assistant","content":%q},"finish_reason":"stop"}],"usage":{"prompt_tokens":20,"completion_tokens":5}}`,
			n, "answer: "+content)
	}
}

func compatToolCall(w http.ResponseWriter, n int, name string, input any) {
	in, _ := json.Marshal(input)
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"id":"c%d","object":"chat.completion","model":"m","choices":[{"index":0,"message":{"role":"assistant","content":null,"tool_calls":[{"id":"call_%d","type":"function","function":{"name":%q,"arguments":%q}}]},"finish_reason":"tool_calls"}],"usage":{"prompt_tokens":20,"completion_tokens":5}}`,
		n, n, name, string(in))
}
