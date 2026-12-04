package main

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/bds421/rho-llm"
)

// liveAgent builds an agent on a real provider, or skips under -short or
// without the key.
func liveAgent(t *testing.T, provider, model, keyEnv string) *agent {
	t.Helper()
	if testing.Short() {
		t.Skip("live test skipped in -short mode")
	}
	key := os.Getenv(keyEnv)
	if key == "" {
		t.Skip(keyEnv + " not set")
	}
	cfg := llm.Config{Provider: provider, Model: model, APIKey: key, MaxTokens: 512, Timeout: 60 * time.Second}
	client, err := llm.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { client.Close() })
	return newAgent(client, cfg)
}

// checkCurrencyRun asserts the model searched first, then called
// currency_convert, and answered with its result (250 USD = 230 EUR).
func checkCurrencyRun(t *testing.T, a *agent) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	answer, trace, err := a.run(ctx, "How much is 250 US dollars in euros? Use the tools.")
	for _, s := range trace {
		t.Logf("%s %s -> %s", s.Tool, s.Input, s.Result)
	}
	if err != nil {
		t.Fatal(err)
	}
	if len(trace) < 2 || trace[0].Tool != searchToolName {
		t.Fatalf("the model did not search first: %+v", trace)
	}
	called := false
	for _, s := range trace {
		called = called || (s.Tool == "currency_convert" && !s.IsError)
	}
	if !called {
		t.Errorf("currency_convert was never called successfully")
	}
	if !strings.Contains(answer, "230") {
		t.Errorf("answer %q does not carry the converted amount 230", answer)
	}
}

// TestLiveToolSearch runs the agent on Claude with every catalog tool
// deferred: the model loads currency_convert through a tool_reference.
func TestLiveToolSearch(t *testing.T) {
	a := liveAgent(t, "anthropic", model, "ANTHROPIC_API_KEY")
	if !a.native {
		t.Fatal("claude model without native tool search")
	}
	checkCurrencyRun(t, a)
}

// TestLiveFallbackOpenAI runs the same agent on OpenAI, which has no tool
// search in rho-llm: the tools array grows instead.
func TestLiveFallbackOpenAI(t *testing.T) {
	a := liveAgent(t, "openai", llm.GetDefaultModel("openai"), "OPENAI_API_KEY")
	if a.native {
		t.Fatal("openai claimed native tool search")
	}
	checkCurrencyRun(t, a)
}
