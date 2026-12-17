package main

import (
	"strings"
	"sync"
	"testing"

	"github.com/bds421/rho-llm"
)

// Google routes these IDs to another model and bills that model's rates
// (gemini-2.5-pro and gemini-2.5-flash since 2026-12-01, gemini-4-argon since
// 2026-12-15). rho-llm v0.21.1 retires them: the request is refused before the
// wire with the successor's name, instead of going out under the old ID and
// being priced at the old row's rate.
var routedGemini = map[string]string{
	"gemini-2.5-pro":   "gemini-3.8-flash",
	"gemini-2.5-flash": "gemini-3.5-flash-lite",
	"gemini-4-argon":   "gemini-4-carbon",
}

func TestRoutedGeminiModelsAreRetired(t *testing.T) {
	for id, want := range routedGemini {
		got, ok := llm.RetiredModelReplacement(id)
		if !ok || got != want {
			t.Errorf("RetiredModelReplacement(%q) = %q, %v; want %q", id, got, ok, want)
		}
		if _, listed := llm.GetModelInfo(id); listed {
			t.Errorf("%s still has a registry row", id)
		}
		if info, ok := llm.GetModelInfo(want); !ok || info.Provider != "gemini" {
			t.Errorf("successor %s = %+v, %v; want a registered gemini row", want, info, ok)
		}
		// No row, no price: the old rate must not be applied any more.
		if c := llm.EstimateCost(llm.CostInput{Model: id, InputTokens: 1_000_000, OutputTokens: 1_000_000}); c != 0 {
			t.Errorf("EstimateCost(%s) = %v, want 0", id, c)
		}
		for _, m := range llm.ModelsByProvider("gemini") {
			if m.ID == id {
				t.Errorf("ModelsByProvider(gemini) still lists %s", id)
			}
		}
	}
}

// Both Gemini protocols refuse a routed ID before any request, on Complete and
// Stream, name the successor and never echo the key.
func TestRoutedGeminiRefusedBeforeTheWire(t *testing.T) {
	clients := map[string]func(*testing.T, *fakeAPI, string, ...func(*llm.Config)) llm.Client{
		"gemini":              geminiClient,
		"gemini-interactions": interactionsClient,
	}
	for provider, newClient := range clients {
		for id, want := range routedGemini {
			t.Run(provider+"/"+id, func(t *testing.T) {
				f := newFake(t, jsonReply(okBody))
				c := newClient(t, f, id)
				_, err := c.Complete(t.Context(), userReq("hi"))
				if err == nil || !strings.Contains(err.Error(), "retired") || !strings.Contains(err.Error(), want) {
					t.Errorf("Complete err = %v, want the retired error naming %s", err, want)
				}
				if err != nil && strings.Contains(err.Error(), fakeKey) {
					t.Error("the retired error leaked the API key")
				}
				r := drain(t, c, userReq("hi"))
				if r.Err == nil || !strings.Contains(r.Err.Error(), want) || len(r.Events) != 0 {
					t.Errorf("Stream err = %v events %d, want the retired error and no events", r.Err, len(r.Events))
				}
				if f.hits() != 0 {
					t.Errorf("%d HTTP requests, want 0", f.hits())
				}
			})
		}
	}
}

// The successor works as a drop-in, and a sibling whose ID merely starts with a
// retired one (gemini-2.5-flash-lite) is NOT caught by the retirement.
func TestSuccessorsAndPrefixSiblingStillWork(t *testing.T) {
	models := []string{"gemini-2.5-flash-lite"}
	for _, want := range routedGemini {
		models = append(models, want)
	}
	for _, model := range models {
		t.Run(model, func(t *testing.T) {
			f := newFake(t, jsonReply(okBody))
			c := geminiClient(t, f, model)
			if _, err := c.Complete(t.Context(), userReq("hi")); err != nil {
				t.Fatal(err)
			}
			if f.hits() != 1 || !strings.Contains(f.req(0).Path, "/"+model+":generateContent") {
				t.Errorf("hits %d path %q, want one request to %s", f.hits(), f.req(0).Path, model)
			}
		})
	}
}

// Many goroutines on one client with a routed ID: every call gets the same
// refusal and none reaches the server (run with -race).
func TestRoutedGeminiRefusalUnderConcurrency(t *testing.T) {
	f := newFake(t, jsonReply(okBody))
	c := geminiClient(t, f, "gemini-4-argon")
	var wg sync.WaitGroup
	errs := make(chan error, 64)
	for range 64 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := c.Complete(t.Context(), userReq("hi"))
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err == nil || !strings.Contains(err.Error(), "gemini-4-carbon") {
			t.Fatalf("err = %v, want the retired error naming gemini-4-carbon", err)
		}
	}
	if f.hits() != 0 {
		t.Errorf("%d HTTP requests, want 0", f.hits())
	}
}
