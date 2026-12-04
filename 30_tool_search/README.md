# Tutorial 30: Tool Search with Deferred Tools

An agent with many tools pays for every definition in every request, and the
model picks worse among many. With tool search the request carries the whole
catalog with `DeferLoading: true` plus one search tool of your own that is not
deferred. The model calls the search; your code answers with `tool_reference`
parts; Anthropic expands each into the deferred definition, and the model calls
the tool on the next turn.

```go
tools := []llm.Tool{searchTool} // not deferred, CacheControl: true
for _, t := range catalog {
    t.DeferLoading = true
    tools = append(tools, t)
}
// The model called find_tools; answer with what the search found:
msg := llm.NewToolResultParts(call.ID, false,
    llm.NewToolReference("currency_convert"), llm.NewToolReference("unit_convert"))
```

The tools array is the same in every request, and the deferred definitions sit
outside the cached prompt prefix, so loading a tool keeps the cache.

The search here (`searchCatalog`) is plain keyword ranking over names and
descriptions. The query is model output: it is cut to 512 bytes, words under
three letters are dropped, and at most five tools come back. A search without
a match answers with text, as a tool result needs content.

## Who takes it

```go
profile, err := llm.ResolveCapabilityProfile(cfg)
native := err == nil && profile.Capabilities.Supports(llm.CapabilityToolSearch)
```

| Provider | Deferred tools / references |
|---|---|
| Anthropic, every registered Claude model | sent as `defer_loading` / `tool_reference` |
| a deployment-scoped model (`Config.ModelCapabilities`) | only if it declares `CapabilityToolSearch` |
| every other provider (OpenAI, Gemini, DeepSeek, Mistral, xAI, ...) | refused before the request is sent (`does not support tool_search`) |

rho-llm refuses rather than drop the flag or the references, since a dropped
reference would leave the model without the tool it asked for.
`NormalizeForProvider` does not translate them either. On those providers this
tutorial's agent falls back to the portable way: the first request carries
only the search tool, a search answers with text ("Loaded tools: ..."), and the
next request adds the found tools as plain tools. That works everywhere, but
the tools array, and so the prompt prefix, changes whenever a tool loads.

`llm.ValidateToolSearch` (also run by every client before sending) refuses what
the API answers with a 400: a deferred tool with `CacheControl`, every tool
deferred, a reference to a tool the request does not define, a reference with
no name, in an error result or outside a tool result.

## Run

```bash
go run .                            # search, capability table, validation (offline)
source ../.env && go run .          # plus a live agent on Claude (ANTHROPIC_API_KEY)
go test -short -race ./...          # offline tests against httptest fakes
go test -run Live -v ./...          # live tests (each skips without its key)
```

## Tests

`fixtures_test.go` has two fakes with a scripted model: an Anthropic Messages
API that checks what the real API checks (cache marker on a deferred tool, all
tools deferred, a reference to a tool that is not deferred), and an
OpenAI-compatible `/chat/completions` that answers 400 when the model would
call a tool missing from `tools`. Covered:

- the search: ranking, limits (negative, huge), a query cut at 512 bytes,
  invalid UTF-8, injection text, stable order;
- the capability check over every registered Claude model, other providers,
  unknown and deployment-scoped models;
- the Anthropic wire: one undeferred search tool with `cache_control`, every
  catalog tool `defer_loading` without it, a byte-identical tools array across
  the run, a search result of `tool_reference` blocks only;
- every invalid shape refused on `Complete` and `Stream` with zero requests
  reaching the fake;
- DeepSeek refusing deferred tools and references before sending, and the
  fallback growing the tools array with neither field on the wire;
- hostile tool calls (non-object input, wrong types, unknown or unloaded
  tools), a model that never stops searching (round limit), and 32 agents on
  one client under `-race`.

Live: `TestLiveToolSearch` (Claude, `ANTHROPIC_API_KEY`) and
`TestLiveFallbackOpenAI` (`OPENAI_API_KEY`) check that the model searched
first, then called `currency_convert`, and answered with its result.
