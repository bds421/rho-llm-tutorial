package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
)

// responsesFake stands in for the OpenAI Responses API. Every turn completes
// and reports InputTokens input tokens, of which CachedTokens were cache
// reads, the way OpenAI reports a turn whose input it silently dropped (a
// handful of tokens for hundreds of thousands of characters).
type responsesFake struct {
	srv          *httptest.Server
	InputTokens  int
	CachedTokens int
	hits         atomic.Int64

	mu       sync.Mutex
	lastBody map[string]any
}

func newResponsesFake(inputTokens, cachedTokens int) *responsesFake {
	f := &responsesFake{InputTokens: inputTokens, CachedTokens: cachedTokens}
	f.srv = httptest.NewServer(http.HandlerFunc(f.serve))
	return f
}

func (f *responsesFake) URL() string { return f.srv.URL }
func (f *responsesFake) Close()      { f.srv.Close() }
func (f *responsesFake) Hits() int   { return int(f.hits.Load()) }

func (f *responsesFake) serve(w http.ResponseWriter, r *http.Request) {
	f.hits.Add(1)
	raw, _ := io.ReadAll(r.Body)
	var body map[string]any
	_ = json.Unmarshal(raw, &body)
	f.mu.Lock()
	f.lastBody = body
	f.mu.Unlock()

	usage := fmt.Sprintf(`{"input_tokens":%d,"output_tokens":12,"input_tokens_details":{"cached_tokens":%d},"output_tokens_details":{"reasoning_tokens":0}}`,
		f.InputTokens, f.CachedTokens)
	completed := `{"id":"resp_1","model":"gpt-5.4-mini","status":"completed","output":[{"type":"message","id":"m1","role":"assistant",` +
		`"content":[{"type":"output_text","text":"Please paste the text you want me to summarise."}]}],"usage":` + usage + `}`
	if stream, _ := body["stream"].(bool); stream {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "event: response.output_text.delta\ndata: {\"type\":\"response.output_text.delta\",\"delta\":\"Please paste the text.\"}\n\n")
		fmt.Fprintf(w, "event: response.completed\ndata: {\"type\":\"response.completed\",\"response\":%s}\n\n", completed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = io.WriteString(w, completed)
}

// longText returns about n characters of neutral prose.
func longText(n int) string {
	const line = "Line of neutral text. "
	return strings.Repeat(line, n/len(line)+1)[:n]
}
