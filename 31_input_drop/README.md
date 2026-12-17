# 31 — A silently dropped input (OpenAI Responses)

Covers `llm.ErrInputDropped`, added in rho-llm v0.21.1.

On `gpt-5.4-mini`, once the text of a request passes about 65,536 tokens, OpenAI
answers `completed` but counts 8 to 231 input tokens: the whole input, system
prompt included, was discarded and the model answered an empty prompt (observed
live 2026-11-24, whatever shape the text has). Only the usage gives it away.

| Topic | Behaviour |
|---|---|
| Detection | The Responses adapter compares the reported input (uncached + cache read + cache write) with the request's text: at least 100,000 characters and fewer than one token per 16 characters is a drop. Complete and Stream. |
| The error | wraps `llm.ErrInputDropped`; `IsContextLength` is true (code that shrinks the input on a context-length error handles it), `IsRetryable` is false (a retry is dropped the same way and billed again). |
| What counts | `RequestTextRunes`: the system prompt, text parts and tool results, in characters (runes, not bytes). Media and tool-call arguments do not count. |
| Other adapters | `llm.CheckInputNotDropped(provider, llm.RequestTextRunes(req), inputTokens)`. Zero or negative usage (not reported) never fires it. |

## Run

```bash
cd 31_input_drop
go run .                      # offline: a fake Responses server, no key, no network
go test -short -race ./...    # offline tests
set -a; . ../.env; set +a
go test -count=1 -run Live -v ./...   # one ~75k-token call to gpt-5.4-mini (~$0.06)
```

The offline tests check the exact threshold (6,250 tokens for 100,000
characters passes, 6,249 is a drop), CJK text (runes, not bytes), a prompt
served mostly from cache (not a drop), what counts as text, that a pooled
client with retries sends the request once, hostile arguments to the exported
check, and concurrency under `-race`.

One library bug found here was fixed in rho-llm v0.21.1 before release:
`CheckInputNotDropped` multiplied the token count by 16, which overflowed for a
huge count and reported a drop.
