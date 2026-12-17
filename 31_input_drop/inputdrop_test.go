package main

import (
	"context"
	"errors"
	"math"
	"strings"
	"sync"
	"testing"

	"github.com/bds421/rho-llm"
)

func responsesClient(t *testing.T, f *responsesFake, mods ...func(*llm.Config)) llm.Client {
	t.Helper()
	cfg := llm.Config{Provider: "openai_responses", Model: "gpt-5.4-mini", APIKey: "sk-test-key", BaseURL: f.URL(), DisableRetries: true}
	for _, m := range mods {
		m(&cfg)
	}
	c, err := llm.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return c
}

func textReq(n int) llm.Request {
	return llm.Request{Messages: []llm.Message{llm.NewTextMessage(llm.RoleUser, longText(n))}}
}

// streamErr drains a stream and reports its error and whether Done came.
func streamErr(c llm.Client, req llm.Request) (err error, done bool) {
	for ev, e := range c.Stream(context.Background(), req) {
		if ev.Type == llm.EventDone {
			done = true
		}
		if e != nil {
			err = e
		}
	}
	return err, done
}

// The documented threshold, exactly: at 100,000 characters the floor is 6,250
// tokens. One token less is a drop; below 100,000 characters nothing fires.
func TestThresholdBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name          string
		chars, tokens int
		dropped       bool
	}{
		{"just below the size floor, 1 token", 99_999, 1, false},
		{"at the floor, exactly 1 per 16", 100_000, 6_250, false},
		{"at the floor, one token short", 100_000, 6_249, true},
		{"observed live: 360k chars, 231 tokens", 360_000, 231, true},
		{"plausible: 360k chars, 70k tokens", 360_000, 70_000, false},
		{"usage not reported", 360_000, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newResponsesFake(tc.tokens, 0)
			defer f.Close()
			c := responsesClient(t, f)
			_, err := c.Complete(context.Background(), textReq(tc.chars))
			if got := errors.Is(err, llm.ErrInputDropped); got != tc.dropped {
				t.Errorf("Complete: dropped=%t (err %v), want %t", got, err, tc.dropped)
			}
			serr, done := streamErr(c, textReq(tc.chars))
			if got := errors.Is(serr, llm.ErrInputDropped); got != tc.dropped || done == tc.dropped {
				t.Errorf("Stream: dropped=%t done=%t (err %v), want dropped=%t", got, done, serr, tc.dropped)
			}
			if tc.dropped && !(llm.IsContextLength(err) && !llm.IsRetryable(err)) {
				t.Errorf("err %v: want context-length and not retryable", err)
			}
		})
	}
}

// The floor counts characters (runes), not bytes: 100,000 CJK characters are
// 300,000 bytes. Counted in bytes, 6,250 tokens would look like a drop.
func TestRunesNotBytes(t *testing.T) {
	cjk := strings.Repeat("漢", 100_000)
	req := llm.Request{Messages: []llm.Message{llm.NewTextMessage(llm.RoleUser, cjk)}}
	if got := llm.RequestTextRunes(req); got != 100_000 {
		t.Fatalf("RequestTextRunes = %d, want 100000", got)
	}
	f := newResponsesFake(6_250, 0)
	defer f.Close()
	if _, err := responsesClient(t, f).Complete(context.Background(), req); err != nil {
		t.Errorf("CJK at the floor flagged as dropped: %v", err)
	}
}

// OpenAI's input_tokens includes cached tokens. A big prompt served mostly
// from cache is NOT a drop: the check must count cache reads as input.
func TestCachedTokensCountAsInput(t *testing.T) {
	f := newResponsesFake(70_000, 69_900) // 100 uncached + 69,900 cached
	defer f.Close()
	resp, err := responsesClient(t, f).Complete(context.Background(), textReq(360_000))
	if err != nil {
		t.Fatalf("a cache-served prompt was flagged as dropped: %v", err)
	}
	if resp.InputTokens+resp.CacheReadTokens != 70_000 {
		t.Errorf("usage = %d uncached + %d cached, want 70000 in total", resp.InputTokens, resp.CacheReadTokens)
	}
}

// Text in the system prompt and in tool results counts too (so a long tool
// result that is dropped is caught), media and tool-call arguments do not.
func TestWhatCountsAsText(t *testing.T) {
	req := llm.Request{
		System: longText(40_000),
		Messages: []llm.Message{
			llm.NewTextMessage(llm.RoleUser, longText(10_000)),
			{Role: llm.RoleAssistant, Content: []llm.ContentPart{{Type: llm.ContentToolUse, ToolUseID: "c1", ToolName: "read",
				ToolInput: map[string]any{"path": longText(500_000)}}}},
			llm.NewToolResultMessage("c1", longText(60_000), false),
		},
	}
	if got := llm.RequestTextRunes(req); got != 110_000 {
		t.Fatalf("RequestTextRunes = %d, want 110000 (system + text + tool result, not tool-call arguments)", got)
	}
}

// A dropped input is not retryable: with retries on and two keys in a pool,
// exactly one request is sent (a retry would be dropped the same way, and
// billed again).
func TestDroppedInputIsNotRetried(t *testing.T) {
	f := newResponsesFake(231, 0)
	defer f.Close()
	c, err := llm.NewClientWithKeys(llm.Config{Provider: "openai_responses", Model: "gpt-5.4-mini", BaseURL: f.URL()},
		[]string{"sk-key-one", "sk-key-two"})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	_, err = c.Complete(context.Background(), textReq(360_000))
	if !errors.Is(err, llm.ErrInputDropped) {
		t.Fatalf("err = %v, want ErrInputDropped", err)
	}
	if f.Hits() != 1 {
		t.Errorf("%d requests sent, want 1: a dropped input must not be retried or rotated", f.Hits())
	}
	if strings.Contains(err.Error(), "sk-key") {
		t.Error("the error leaks an API key")
	}
}

// Hostile inputs to the exported check: it must never panic, never fire on
// unreported or negative usage, and never fire on a huge token count because
// tokens*16 overflowed.
func TestCheckInputNotDroppedHostile(t *testing.T) {
	for _, tc := range []struct {
		name          string
		runes, tokens int
		dropped       bool
	}{
		{"negative runes", -1, 1, false},
		{"negative tokens (TokensNotReported)", 500_000, llm.TokensNotReported, false},
		{"min int tokens", 500_000, math.MinInt, false},
		{"max runes, 1 token", math.MaxInt, 1, true},
		{"huge token count must not overflow into a drop", math.MaxInt, math.MaxInt/8 + 1, false},
		{"max both", math.MaxInt, math.MaxInt, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := llm.CheckInputNotDropped("p", tc.runes, tc.tokens)
			if got := errors.Is(err, llm.ErrInputDropped); got != tc.dropped {
				t.Errorf("CheckInputNotDropped(%d, %d) = %v, want dropped=%t", tc.runes, tc.tokens, err, tc.dropped)
			}
		})
	}
}

// One client, many goroutines, half dropped and half fine: each call gets
// its own verdict (run with -race).
func TestConcurrentVerdicts(t *testing.T) {
	dropped, fine := newResponsesFake(231, 0), newResponsesFake(90_000, 0)
	defer dropped.Close()
	defer fine.Close()
	cd, cf := responsesClient(t, dropped), responsesClient(t, fine)
	var wg sync.WaitGroup
	errs := make(chan string, 64)
	for i := range 64 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c, wantDrop := cf, false
			if i%2 == 0 {
				c, wantDrop = cd, true
			}
			_, err := c.Complete(context.Background(), textReq(360_000))
			if errors.Is(err, llm.ErrInputDropped) != wantDrop {
				errs <- err.Error()
			}
		}()
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Error(e)
	}
}
