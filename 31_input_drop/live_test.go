package main

import (
	"errors"
	"os"
	"testing"
	"time"

	"github.com/bds421/rho-llm"
)

// Live: skipped under -short and without OPENAI_API_KEY. It sends about
// 75,000 tokens to gpt-5.4-mini (roughly $0.06). Either outcome is a pass as
// long as it is consistent: OpenAI still drops the input (ErrInputDropped),
// or it fixed it and the reported usage covers the text. What must never
// happen is a completed turn whose usage is below the floor.
//
//	set -a; . ../.env; set +a; go test -count=1 -run Live -v ./...
func TestLiveLargeInputIsCountedOrRefused(t *testing.T) {
	if testing.Short() {
		t.Skip("live test: skipped under -short")
	}
	key := os.Getenv("OPENAI_API_KEY")
	if key == "" {
		t.Skip("live test: OPENAI_API_KEY not set")
	}
	c, err := llm.NewClient(llm.Config{Provider: "openai_responses", Model: "gpt-5.4-mini", APIKey: key,
		Timeout: 3 * time.Minute, DisableRetries: true})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	req := llm.Request{
		System:    "Reply with the number of the last line only.",
		Messages:  []llm.Message{llm.NewTextMessage(llm.RoleUser, longText(300_000))},
		MaxTokens: 50,
	}
	resp, err := c.Complete(t.Context(), req)
	if errors.Is(err, llm.ErrInputDropped) {
		t.Logf("OpenAI still drops the input: %v", err)
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	counted := resp.InputTokens + resp.CacheReadTokens + resp.CacheCreationTokens
	if counted*16 < llm.RequestTextRunes(req) {
		t.Fatalf("completed with %d input tokens for %d characters, and no ErrInputDropped", counted, llm.RequestTextRunes(req))
	}
	t.Logf("OpenAI counted the input (%d tokens): the drop is fixed upstream", counted)
}
