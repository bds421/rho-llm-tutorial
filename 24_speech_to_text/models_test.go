package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	llm "github.com/bds421/rho-llm"
)

// Every column must name a model the library knows can transcribe, and none a
// retired one: a stale ID otherwise only shows up as a red column at run time.
func TestEveryCandidateModelIsRegisteredAndTranscribes(t *testing.T) {
	seen := map[string]bool{}
	for _, c := range candidates {
		if c.Unsupported != "" {
			continue
		}
		if seen[c.ID] {
			t.Errorf("duplicate column id %q", c.ID)
		}
		seen[c.ID] = true
		if next, retired := llm.RetiredModelReplacement(c.Model); retired {
			t.Errorf("%s uses retired %s (use %s)", c.ID, c.Model, next)
			continue
		}
		info, ok := llm.GetModelInfo(c.Model)
		if !ok {
			t.Errorf("%s: %s is not in the registry", c.ID, c.Model)
			continue
		}
		if !info.Capabilities.Supports(llm.CapabilityTranscription) {
			t.Errorf("%s: %s does not advertise transcription", c.ID, c.Model)
		}
		if c.USDPerMinute <= 0 {
			t.Errorf("%s: no cost-column price", c.ID)
		}
	}
}

// geminiSTTFake answers generateContent like a dedicated transcription model
// and records each request body and path.
type geminiSTTFake struct {
	mu     sync.Mutex
	paths  []string
	bodies []map[string]any
}

func (f *geminiSTTFake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	raw, _ := io.ReadAll(r.Body)
	var body map[string]any
	_ = json.Unmarshal(raw, &body)
	f.mu.Lock()
	f.paths = append(f.paths, r.URL.Path)
	f.bodies = append(f.bodies, body)
	f.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	_, _ = io.WriteString(w, `{"candidates":[{"finishReason":"STOP","content":{"parts":[`+
		`{"audioTranscription":{"text":"zwei Weckerl"}},{"audioTranscription":{"text":"und ein Kipferl"}}]}}]}`)
}

func transcribe1Client(t *testing.T, baseURL string) llm.ModalityClient {
	t.Helper()
	c, err := llm.NewModalityClient(llm.Config{
		Provider: "gemini", Model: "gemini-transcribe-1", APIKey: "test-key",
		BaseURL: baseURL + "/v1beta/models", DisableRetries: true, Timeout: 5 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return c
}

// gemini-transcribe-1 (rho-llm v0.21.1) is a dedicated model like 3.5
// Transcribe: the audio goes alone, language and vocabulary travel in
// audioTranscriptionConfig, the transcript comes back in audioTranscription
// parts, and a free-text prompt is refused before any request.
func TestGeminiTranscribe1WireShape(t *testing.T) {
	fake := &geminiSTTFake{}
	srv := httptest.NewServer(fake)
	defer srv.Close()
	c := transcribe1Client(t, srv.URL)

	if _, err := c.TranscribeAudio(context.Background(), llm.TranscriptionRequest{
		Audio: wav, MediaType: "audio/wav", Prompt: "transcribe this please",
	}); err == nil {
		t.Fatal("a free-text prompt was accepted for a dedicated transcription model")
	}
	text, err := c.TranscribeAudio(context.Background(), llm.TranscriptionRequest{
		Audio: wav, MediaType: "audio/wav", Language: "de-AT", Vocabulary: []string{"Weckerl", "Kipferl"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if text != "zwei Weckerl und ein Kipferl" {
		t.Errorf("transcript = %q", text)
	}
	fake.mu.Lock()
	defer fake.mu.Unlock()
	if len(fake.paths) != 1 {
		t.Fatalf("%d requests, want 1 (the refused prompt must not reach the wire)", len(fake.paths))
	}
	if !strings.HasSuffix(fake.paths[0], "/gemini-transcribe-1:generateContent") {
		t.Errorf("path = %q", fake.paths[0])
	}
	parts := fake.bodies[0]["contents"].([]any)[0].(map[string]any)["parts"].([]any)
	if len(parts) != 1 || parts[0].(map[string]any)["inlineData"] == nil {
		t.Errorf("want the audio part alone, got %v", parts)
	}
	gc, _ := fake.bodies[0]["generationConfig"].(map[string]any)
	cfg, _ := gc["audioTranscriptionConfig"].(map[string]any)
	if langs, _ := cfg["languageCodes"].([]any); len(langs) != 1 || langs[0] != "de-AT" {
		t.Errorf("languageCodes = %v", cfg["languageCodes"])
	}
	if vocab, _ := cfg["customVocabulary"].([]any); len(vocab) != 2 {
		t.Errorf("customVocabulary = %v", cfg["customVocabulary"])
	}
}

// Hostile: broken, truncated or blocked replies and empty audio never pass as a
// transcript; only a clean STOP with no parts (silence) is an empty one.
func TestGeminiTranscribe1HostileReplies(t *testing.T) {
	for name, reply := range map[string]string{
		"no candidates": `{"candidates":[]}`,
		"not json":      `<html>proxy error</html>`,
		"truncated":     `{"candidates":[{"finishReason":"MAX_TOKENS","content":{"parts":[{"audioTranscription":{"text":"zwei"}}]}}]}`,
		"safety block":  `{"candidates":[{"finishReason":"SAFETY"}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w, reply)
			}))
			defer srv.Close()
			text, err := transcribe1Client(t, srv.URL).TranscribeAudio(context.Background(),
				llm.TranscriptionRequest{Audio: wav, MediaType: "audio/wav"})
			if err == nil {
				t.Errorf("reply %s gave transcript %q and no error", reply, text)
			}
		})
	}
	// The one empty reply that IS a transcript: STOP with no parts is silence
	// (the library's documented contract), so "" comes back with no error.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"candidates":[{"finishReason":"STOP","content":{"parts":[]}}]}`)
	}))
	defer srv.Close()
	if text, err := transcribe1Client(t, srv.URL).TranscribeAudio(context.Background(),
		llm.TranscriptionRequest{Audio: wav, MediaType: "audio/wav"}); err != nil || text != "" {
		t.Errorf("silence = %q, %v; want an empty transcript and no error", text, err)
	}
	if _, err := transcribe1Client(t, "http://127.0.0.1:1").TranscribeAudio(context.Background(),
		llm.TranscriptionRequest{Audio: nil, MediaType: "audio/wav"}); err == nil {
		t.Error("empty audio accepted")
	}
}

// Live: skipped under -short and without GEMINI_API_KEY. One short synthetic
// clip ("the quick brown fox ... lazy dog"), well under a cent.
//
//	set -a; . ../.env; set +a; go test -count=1 -run Live -v ./...
func TestLiveGeminiTranscribe1(t *testing.T) {
	if testing.Short() {
		t.Skip("live test: skipped under -short")
	}
	key := os.Getenv("GEMINI_API_KEY")
	if key == "" {
		t.Skip("live test: GEMINI_API_KEY not set")
	}
	audio, err := os.ReadFile("testdata/speech.wav")
	if err != nil {
		t.Fatal(err)
	}
	c, err := llm.NewModalityClient(llm.Config{Provider: "gemini", Model: "gemini-transcribe-1", APIKey: key, Timeout: 2 * time.Minute, DisableRetries: true})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	text, err := c.TranscribeAudio(t.Context(), llm.TranscriptionRequest{Audio: audio, MediaType: "audio/wav", Language: "en"})
	if err != nil {
		t.Fatal(err)
	}
	lower := strings.ToLower(text)
	for _, w := range []string{"quick", "brown", "fox", "lazy", "dog"} {
		if !strings.Contains(lower, w) {
			t.Fatalf("transcript %q is missing %q", text, w)
		}
	}
	t.Logf("transcript: %q", text)
}
