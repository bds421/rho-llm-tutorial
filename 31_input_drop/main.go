// Tutorial 31 — a silently dropped input (OpenAI Responses API).
//
// On gpt-5.4-mini, once the text of a request passes about 65,536 tokens,
// OpenAI answers "completed" but counts 8 to 231 input tokens: the whole
// input, system prompt included, was discarded and the model answered an
// empty prompt. Nothing in the reply says so except the usage. rho-llm
// v0.21.1 turns such a turn into an error wrapping llm.ErrInputDropped.
//
// Everything here runs offline against a fake Responses server; the live
// reproduction is in live_test.go (gated, it sends ~75k tokens).
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/bds421/rho-llm"
	_ "github.com/bds421/rho-llm/provider"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	// A 300,000-character document: about 75,000 tokens of English.
	doc := longText(300_000)
	req := llm.Request{
		System:   "Summarise the document in one sentence.",
		Messages: []llm.Message{llm.NewTextMessage(llm.RoleUser, doc)},
	}
	runes := llm.RequestTextRunes(req)

	// =========================================================================
	// Step 1: the check on its own
	// =========================================================================
	fmt.Println("=== Step 1: CheckInputNotDropped ===")
	floor := (runes + 15) / 16 // one token per 16 characters, rounded up
	fmt.Printf("  the request carries %d characters of text; the floor is one token per 16, rounded up (%d)\n", runes, floor)
	for _, tokens := range []int{231, floor - 1, floor, 75_000, 0} {
		err := llm.CheckInputNotDropped("openai", runes, tokens)
		verdict := "ok"
		if err != nil {
			verdict = "DROPPED"
		}
		fmt.Printf("  %7d input tokens reported -> %s\n", tokens, verdict)
	}
	fmt.Println("  (0 means usage was not reported: never treated as a drop)")
	fmt.Println()

	// =========================================================================
	// Step 2: the Responses adapter applies it to every turn
	// =========================================================================
	fmt.Println("=== Step 2: a dropped turn through the client ===")
	for _, tc := range []struct {
		label  string
		tokens int
	}{
		{"OpenAI counted 75,000 tokens", 75_000},
		{"OpenAI counted 231 tokens", 231},
	} {
		fake := newResponsesFake(tc.tokens, 0)
		client, err := llm.NewClient(llm.Config{Provider: "openai_responses", Model: "gpt-5.4-mini", APIKey: "sk-offline", BaseURL: fake.URL()})
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		resp, err := client.Complete(ctx, req)
		switch {
		case errors.Is(err, llm.ErrInputDropped):
			// Not retryable (a retry is dropped the same way), but it IS a
			// context-length error: code that shrinks the input on
			// IsContextLength handles this case for free.
			fmt.Printf("  %-30s -> ErrInputDropped (context length: %t, retryable: %t, requests sent: %d)\n",
				tc.label, llm.IsContextLength(err), llm.IsRetryable(err), fake.Hits())
		case err != nil:
			fmt.Printf("  %-30s -> unexpected error: %v\n", tc.label, err)
		default:
			fmt.Printf("  %-30s -> answer %q\n", tc.label, resp.Content)
		}
		_ = client.Close()
		fake.Close()
	}
	fmt.Println()

	// =========================================================================
	// Step 3: what to do about it
	// =========================================================================
	fmt.Println("=== Step 3: handling it ===")
	fmt.Println("  - split the input (several smaller turns, or retrieval instead of the whole text)")
	fmt.Println("  - or send it to a model that takes it (Gemini and Claude have 1M-token windows)")
	fmt.Println("  - other adapters can apply the same check:")
	fmt.Println("      llm.CheckInputNotDropped(provider, llm.RequestTextRunes(req), resp.InputTokens+resp.CacheReadTokens+resp.CacheCreationTokens)")
}
