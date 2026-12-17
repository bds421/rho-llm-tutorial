# Changelog

## v0.5.1 — 2026-12-17

### Added

- 31 `31_input_drop`: `ErrInputDropped`, OpenAI Responses completing a turn
  whose large input it discarded. Offline walkthrough and hostile tests against
  a fake Responses server (exact threshold, runes not bytes, cache reads, what
  counts as text, a pooled client with retries sends once, hostile arguments,
  concurrency) and a gated live test. The overflow test found a rho-llm bug,
  fixed in v0.21.1 before release.
- 24 `24_speech_to_text`: a Gemini Transcribe 1 column, a wire test for it
  (dedicated request shape, prompt refused, hostile replies, silence is an
  empty transcript), a gated live test on a synthetic clip, and a check that
  every column names a registered, unretired transcription model.
- 28 `28_gemini_frontier`: the retired IDs Google routes to another model
  (`gemini-2.5-pro`, `gemini-2.5-flash`, `gemini-4-argon`) are refused before
  the request on both protocols, naming the successor (`retired_test.go`).

### Changed

- Every module requires rho-llm v0.21.1: the 2026-12-17 registry sweep,
  Gemini Transcribe 1, Go 1.26.12, `ErrInputDropped`.
- 28: fixtures moved off the retired IDs (`gemini-2.5-flash-lite` keeps the
  sampling-controls contrast, Neon replaces Argon in the Gemini 4 lists).
- 06: the alias table marks `grok-code` as retired (`grok-build-0.1`, use
  `grok-4.7`) via `RetiredModelReplacement`.
- 20, 21, 22: configs drop `gemini-4-argon` (21 and 22 use `gemini-4-carbon`)
  and `grok-build-0.1`; the comments name the retired models.

## v0.5.0

### Added

- 30 `30_tool_search`: Anthropic tool search with deferred tools. The whole
  catalog goes out with `DeferLoading`, a custom `find_tools` search answers
  with `NewToolReference` parts, `CapabilityToolSearch` decides between that
  and the portable fallback (a tools array that grows as tools load), and
  `ValidateToolSearch` refusals are shown. Offline tests against Anthropic and
  OpenAI-compatible fakes (wire shape, refusals with no request sent, hostile
  tool calls, round limit, concurrency) and gated live tests on Claude and
  OpenAI.

### Changed

- Every module requires rho-llm v0.21.0 (tool search with deferred tools).

## v0.4.2 — 2026-11-24

### Changed

- Every module requires rho-llm v0.20.2: Gemini 4 Neon, content parts in their
  original order on OpenAI-compatible hosts and the Responses API, and a
  registry sweep that defaults belong to their own provider family.
- 28 `28_gemini_frontier`: Gemini 4 Neon in the registry, cost and thinking
  tests (`xhigh` on Neon like Hydrogen, on both protocols). The
  unregistered-Gemini-4 test now uses a made-up ID, since Neon is registered.
- 20 `20_capability_test`: the IQ test config lists every current Gemini chat
  model (3.5 Flash, 3.5 Flash Lite, 3.6/3.7 Flash, 3.1 Pro custom tools,
  4 Neon) and two `gemini-interactions` entries.

## v0.4.1 — 2026-11-23

### Changed

- Every module requires rho-llm v0.20.1, which writes the cache marker of a
  tool result on the Anthropic wire. No tutorial changes.

## v0.4.0 — 2026-11-18

### Added

- 26 `26_documents`: PDF input on every protocol (Anthropic `document`, Gemini
  `inlineData`, Responses `input_file`, OpenAI-compatible `file`, Mistral
  `document_url`, xAI refused before the request), with offline wire tests
  (hostile documents, many PDFs, concurrency) and live tests on five providers.
- 27 `27_message_threads`: Anthropic message threads through `Session` and
  `WithMessageThreads()`, against a fake Messages API that implements thread
  semantics (delta turns, every fallback, error codes, concurrency), plus a
  live test. Threads shrink the request (12.3 KB → 3.7 KB over 4 turns); they
  do not cut billed input tokens.
- 28 `28_gemini_frontier`: Gemini 4 thinking levels, caching refusal, long
  decode across continuation hops (fake server), finish reasons, sampling-key
  refusals and the `gemini-interactions` preset, with live tests.
- 29 `29_perplexity_agent`: the unchanged `perplexity` (Sonar) preset and the
  opt-in `perplexity-agent` preset, separate catalogs, cache-read pricing and
  the Responses stream hardening; offline only (no Perplexity key), plus a
  live OpenAI streamed-tool-call check.
- `make test-features` (offline, part of `test-all`) and `make
  test-features-live`.
- CLAUDE.md: the DEV step for adapting to an unreleased rho-llm.

### Changed

- All 26 existing modules updated to rho-llm v0.20.0 (from v0.15.0).
- 13: `llm.GetAvailableModels` (removed in rho-llm v0.17.0) replaced by a small
  `modelIDs` helper over `llm.ModelsByProvider`.
- 20: `gemini-4-carbon` and `gemini-4-hydrogen` added, `gpt-6.2-sol` listed.

### Found and fixed in rho-llm v0.20.0 by these tests

- A trailing slash in `BaseURL` made `//` request paths (29).
- An empty Gemini long-decode hop dropped the earlier hops' text (28).
- `gemini-interactions` did not refuse top-level sampling keys (28).

## v0.3.12 — 2026-11-10

### Changed

- All 26 modules updated to rho-llm v0.15.0 (from v0.14.0).
- Retired xAI models replaced. xAI answers `grok-3(-mini)`, `grok-4-0709`,
  `grok-4(-1)-fast-*` and `grok-code-fast-1` with grok-4.3 / grok-build-0.1,
  and rho-llm v0.15.0 now refuses them:
  - 20: `grok-4.3`, `grok-4.20-0309-non-reasoning`, `grok-4.7` and
    `grok-build-0.1`, with grok-4.6, 4.5 and 4.20 reasoning commented out.
  - 21 and 22: `grok-4.3` and `grok-4.20-0309-non-reasoning`.
- 20: `mistral-large-4-0` replaces Mistral Large 3, which Mistral deprecated
  on 2026-10-31.
- 25: the canary tests `claude-fable-5-2` (released 2026-11-09) instead of
  Fable 5.1. Take a new baseline.

## v0.3.11 — 2026-11-08

### Changed

- All 26 modules updated to rho-llm v0.14.0 (from v0.10.1); no tutorial code
  changes. Every module builds and vets, and the offline `-race` suites (19, 23,
  24, 25) pass.

## v0.3.10 — 2026-11-03

### Changed

- All 26 modules updated to rho-llm v0.10.1 (from v0.10.0); all other
  dependencies at their latest versions. v0.10.1 fixes Gemini 3+ replies being
  cut off by their own thinking at small `MaxTokens`.
- Tutorials moved to the current models: `claude-haiku-5-5` (02, 04, 05, 09,
  11, 15, 18, root demo), `gemini-3.8-flash` (01, 03, 04, 07, 09, 10, 15, 18,
  23, root demo), `claude-opus-5-5`/`claude-sonnet-5-5`/`gpt-6.1-sol`/
  `gpt-6-luna`/`grok-4.7` in 06, `gpt-6-luna` in 04 and 08. Tutorial 12 uses
  `gemini-3.1-flash-lite` and `gemini-3.5-flash-lite`, because its temperature
  demo needs a model that still accepts sampling controls.
- Kept on purpose: `claude-sonnet-4-6` in 04 (per-request `ThinkingBudget`)
  and 08 (`Config.Temperature`), and `claude-haiku-4-5-20251001` in 04's
  budget test. Claude 4.7+ models reject both settings.
- Tutorials 20, 21 and 22 also benchmark `claude-haiku-5-5`,
  `claude-sonnet-5-5`, `claude-opus-5-5`, `gemini-3.8-flash`,
  `gemini-4-argon` and `grok-4.7`. Tutorial 21: `gpt-5-nano` (announced
  shutdown) replaced by `gpt-6-luna`.
- Tutorial 25: Haiku 4.5 (temperature 0) replaced by `claude-haiku-5-5`,
  `claude-sonnet-5-5` added, and `gemini-3.5-flash` (deprecated, routed to
  3.8 Flash by Google) replaced by `gemini-3.8-flash`.

### Fixed

- Tutorials no longer use models with an announced shutdown:
  `gemini-2.5-flash` (Google shuts it down 2026-12-01), `gemini-2.5-flash-lite`
  (limited access), `gpt-5-nano`, `gpt-4.1` and `gpt-5.4-nano`. Tutorial 20
  drops the commented-out `gemini-2.0-flash` and `gemini-3-pro-preview`, both
  shut down.

## v0.3.9 — 2026-11-01

### Changed

- All 26 modules updated to rho-llm v0.10.0 (from v0.9.5) and Go 1.27.3
  (from 1.27.1); all other dependencies at their latest versions. Docs updated.
- Tutorial 25: `claude-opus-5-5` is now in the rho-llm registry, so its
  `capabilities` override is removed. The commented-out models point at
  `gpt-6.1-sol` and `grok-4.7`, and the README asks for a new baseline after
  a library upgrade (v0.10.0 changed how thinking is requested from Claude
  4.7+ models).
- Tutorial 23: the README notes that Fable 5.1, Opus 5.5 and Sonnet 5.5
  reject the forced `tool_choice` this tutorial uses.

### Fixed

- Configs no longer list models rho-llm rejects. Tutorial 21: `gpt-4.1-nano`
  (retired) replaced by `gpt-5.6-luna`, and the retired `mistral-small-2506`
  removed. Tutorial 20: retired `mistral-small-2506` removed,
  `gemini-3.1-flash-lite-preview` replaced by the registered
  `gemini-3.1-flash-lite`, the unregistered Ollama models `qwen3:14b` and
  `mistral:7b` commented out, and retired commented-out entries deleted.

## v0.3.8 — 2026-11-01

### Added

- Tutorial 25: drift canary for detecting a nerfed, quantized or rerouted
  model API. Eleven seeded task families with exact checkers: `intent` and
  `instruct_persist` (understanding terse, typo-laden, mixed-language user
  messages, distilled from real agent sessions where the model misread the
  user), agentic record work (`log_count`, `superseded`, `progress_state`,
  `cli_flags`, `cost_choice`) and quantization-sensitive precision
  (`arith_mul`, `var_track`, `kv_recall`, `str_reverse`). Logs served model,
  tokens, latency, stop reason and refusals per answer to JSONL; `compare`
  runs paired McNemar (fixed set) or Fisher tests plus Mann–Whitney on tokens
  and exits 3 on a significant drop. Per-model `capabilities` declare models
  not yet in the rho-llm registry. Built on rho-llm v0.9.5 and Go 1.27.1.
- Offline tests for tutorial 25 (`make test-canary`, also in `test-all` and CI).

### Changed

- All 26 modules updated to rho-llm v0.9.5 (from v0.7.5) and Go 1.27.1
  (from 1.26.8); all other dependencies at their latest versions. Docs updated.
- gofmt alignment fixes in tutorials 01, 04, 08, 17 and 21.

### Fixed

- Tutorial 20: `TestAnalyzeProblematicPrompts` now skips when Ollama is not
  reachable or `deepseek-r1:14b` is not pulled, instead of failing after 90 s
  of retries.
- Tutorial 18: the cost estimate now includes `ThinkingTokens`. Gemini (and,
  since rho-llm v0.9.5, the OpenAI Responses API) report reasoning separately
  from `OutputTokens`, so thinking turns were under-priced.

## v0.3.7 — 2026-10-06

### Added

- Tutorial 24: speech-to-text comparison web app (localhost only). One browser
  recording is transcribed in parallel by Google Gemini 3.5 Transcribe and
  Gemini 3.5 Flash Lite, OpenAI gpt-transcribe and gpt-4o-mini-transcribe, and
  xAI Grok Voice Transcribe 2.0 through rho-llm's `TranscribeAudio`; Anthropic
  is shown as having no speech-to-text API. Shows transcript, latency,
  approximate cost and word error rate against a reference, with an editable
  vocabulary list. Transcribes automatically on Stop; logs every request to
  `stt.log`.
- Offline break tests for tutorial 24 (`make test-stt`, also in CI and
  `test-all`): invalid uploads and languages rejected before any paid call,
  chunked oversize bodies, client disconnect cancelling provider calls, slow
  providers isolated by timeout, failures isolated per column, concurrent
  requests under `-race`, loopback-only binding.

### Changed

- Tutorial 24 requires rho-llm v0.9.0 (Gemini Transcribe, xAI STT,
  transcription vocabulary).

## v0.3.6 — 2026-09-17

### Changed

- Upgrade `actions/checkout` from v4 to v7 and `actions/setup-go` from v5 to
  v6, using the root `go.mod` as the CI toolchain authority.
- Run Tutorial 23's offline race tests in GitHub Actions alongside Tutorial 19's
  stress suite.

## v0.3.5 — 2026-09-17

### Added

- Tutorial 23: bounded food-photo nutrition CLI with a forced structured tool result, optional kcal/macronutrient reference errors, local image/result validation, and offline tests.
- Nutrition5k and SNAPMe evaluation/download/citation guidance; no automatic dataset downloads or bundled media. SNAPMe is evaluation-only and must not be used for training.
- Include tutorial 23 in module maintenance and offline `test-all` checks (24 modules including root).

### Changed

- Upgrade all 24 Go modules to `github.com/bds421/rho-llm v0.7.5`.

## v0.3.4 — 2026-09-17

### Changed
- Upgrade all 23 Go modules (22 tutorials/test suites plus root) to `github.com/bds421/rho-llm v0.7.4` and Go 1.26.8.
- Compile all packages and test binaries in `make build-all` without running live services; clarify offline and live verification commands in the README.
- Mark the earlier QA report as historical rather than claiming current API coverage.

### Fixed
- Migrate tutorial 22 from the retired GitLab module path and include it in every module maintenance/check loop.
- Stop Makefile loops immediately when a module fails, so later successes cannot hide failures.
- Replace tutorial 05's removed `llm.Backoff` calls with `RetryPolicy.Delay`; migrate tutorial 19's backoff tests to the same supported API.
- Correct tutorial 02's successful stream completion contract and preserve assistant tool calls in tutorial 10's conversation history.
- Correct the README's tutorial count and document the live dependencies of tutorials 20–22.

## v0.3.3 — 2026-04-04

### Changed
- Bump `rho/llm` dependency from v0.2.3 to v0.2.7 across all 23 modules + root — gains Gemma 4 registry entries (with thinking + tool support), thinking budget clamping, `NewSystemMessage()` helper, and new providers (DashScope, DeepSeek, Cohere)

### Added
- **20_capability_test/config.yaml**: Gemma 4 models (`gemma4:e4b`, `gemma4:26b`, `gemma4:31b`) — benchmarked at 93.5% / 80.6% / 80.6%
- **main.go**: Update Ollama demo from `gemma3:4b` to `gemma4:e4b`
- **13_registry_deep/main.go**: Add `dashscope` and `ollama` to provider list

### Removed
- Stale `test_new_models.go` scratch file (models now covered by capability test config)

## v0.3.2 — 2026-03-24

### Changed
- Bump `rho/llm` dependency from v0.2.1 to v0.2.3 across all 22 modules + root
- v0.2.2 added `ThinkingBudgetTokens`, per-request `ThinkingBudget`, `ReasoningSummary`, new `ThinkingMinimal`/`ThinkingXHigh` levels
- v0.2.3 fixed Gemini adapter sending `thinkingConfig` at wrong JSON level (top-level instead of inside `generationConfig`)

### Added — Tutorial 04 (Thinking) extensions
- `thinking_budget_test.go` — live integration tests for ThinkingBudget across all three providers:
  - **Anthropic** (`claude-haiku-4-5-20251001`): per-request `ThinkingLevel` + `ThinkingBudget` override
  - **Gemini** (`gemini-2.5-flash`): native thinking verification (explicit `ThinkingLevel` was broken in v0.2.2, fixed in v0.2.3)
  - **OpenAI** (`gpt-5.4-nano`): `ThinkingLevel` + `ReasoningSummaryDetailed` via Responses API
- `TestThinkingBudgetTokensDefaults` — unit test for `ThinkingBudgetTokens()` helper across all levels (minimal→1024, low→4096, medium→16384, high→65536, xhigh→128000) plus custom override
- `TestReasoningSummaryConstants` — verifies `ReasoningSummaryNone`/`Auto`/`Detailed`/`Concise` values
- Steps 4–6 in `main.go`: `ThinkingBudgetTokens` demo, per-request `ThinkingBudget` override, `ReasoningSummary` constants

### Added — Tutorial 22 (Cloud CTL HTTP Tool Use)
- New tutorial module with HTTP-based tool use tests

### Improved — CLAUDE.md
- Document `.env` file for API keys and testing workflow (start small, avoid full IQ test)

## v0.3.1 — 2026-03-18

### Added — Tutorial 18 (Content Model) live vision tests
- `TestGeminiVisionDescribesImage` — sends a real image to Gemini 2.5 Flash, verifies it identifies a golden retriever (skipped without `GEMINI_API_KEY`)
- `TestAnthropicVisionDescribesImage` — sends the same image to Anthropic Haiku, verifies the response (skipped without `ANTHROPIC_API_KEY`)
- Test image: golden retriever cropped from [robert-mcdermott/LLM-Image-Classification](https://github.com/robert-mcdermott/LLM-Image-Classification) dataset (`testdata/dog.png`)

## v0.3.0 — 2026-03-18

### Changed — **Breaking** (rho/llm v0.2.1)
- Bump `rho/llm` dependency from v0.1.22 to v0.2.1 across all 22 modules
- **`Config.Temperature`** changed from `float64` to `*float64` — `nil` means "use provider default, don't send on wire". Updated tutorials 08 and 12.
- **`EstimateCost`** replaced with `EstimateCost(CostInput)` — accepts `ThinkingTokens`, `CacheCreateTokens`, `CacheReadTokens` for accurate pricing. Updated tutorials 06, 08, 15, 18.
- **`Config.Temperature` display** in tutorial 13 now handles nil pointer

## v0.2.9 — 2026-03-18

### Improved — Tutorial 15 (Multi-Provider Comparison)
- Document token budget tradeoff for reasoning models — models with `info.Thinking == true` consume output tokens for chain-of-thought before producing visible answers
- Increase Ollama Qwen3 `MaxTokens` from 1024 to 2048 for reliable answers on longer prompts
- Show `[thinks]` registry tag in streaming output via `llm.GetModelInfo`
- Unify `MaxTokens` to 100 for non-reasoning providers (Gemini, Anthropic)
- Bump `rho/llm` dependency to v0.1.22 — exposes `ThinkingTokens` on `llm.Response`

### Added — Tutorial 15 integration tests
- `TestGeminiThinkingModelReturnsContent` — verifies Gemini adapter's `maxOutputTokens` padding produces non-empty content (skipped without `GEMINI_API_KEY`)
- `TestOllamaThinkingModelReturnsContent` — verifies Ollama reasoning field parsed into `resp.Thinking` and content is non-empty with sufficient budget (skipped without Ollama)

## v0.2.8 — 2026-03-18

### Added — Capability test questions (tutorial 20)
- **Level 4**: `logic-alpha-sequence` — digits sorted alphabetically by English name (→ 0)
- **Level 5**: `advanced-logic-grid` — 8-constraint multi-variable deduction (5 scientists, 5 elements, 5 floors)
- **Level 5**: `advanced-calculator` — minimum button presses ×2/+1 to reach 100 (→ 8, work-backwards strategy)
- **Level 5**: `advanced-self-referential` — self-describing 10-digit sequence (→ 6210001000)
- **Level 5**: `advanced-epistemic` — three-logician epistemic reasoning with elimination (→ 3)
- **Level 5**: `advanced-clock-trisection` — impossibility proof: three hands never trisect (→ 0)

### Improved — Tutorial 18 (Content Model)
- Add live vision API demo (Step 8): sends base64 image to Gemini, displays response + cost
- Demonstrate `NewImageMessage` helper and `ValidateImageSource` (Step 7)
- Bump `rho/llm` dependency from v0.1.20 to v0.1.21 — adds image/vision support for all 3 adapters

### Fixed
- **Validator logic**: `not_expected` now only fires when `expected` is absent — correct answers with intermediate work (e.g., showing `1/8` en route to `1/7`) no longer cause false failures

## v0.2.7 — 2026-03-18

### Changed
- Bump `rho/llm` dependency from v0.1.18 to v0.1.20 — adds thinking/reasoning content parsing for Gemini and OpenAI-compat providers

### Improved — Tutorial 15 (Multi-Provider Comparison)
- Display `resp.Thinking` content for models that reason by default (Gemini 2.5 Flash, Ollama Qwen3)
- Add `EstimateCost` to streaming comparison output
- Handle `EventThinking` stream events, show accumulated thinking size
- Increase Ollama Qwen3 `MaxTokens` from 50 to 1024 — reasoning models need headroom for chain-of-thought + answer
- Update tutorial header to mention thinking/reasoning content

## v0.2.6 — 2026-03-18

### Added
- **20_capability_test**: `-config` flag to specify a custom model config YAML (`go test -config config_run.yaml`)
- **20_capability_test**: `-short` mode runs English only, skipping DE/ES (3× faster)

### Changed — Capability test questions (tutorial 20)
- **Level 3** (Cognitive Reflection): Replace "switches" lateral-thinking riddle with "pills" CRT trap (intuitive 90 vs correct 60)
- **Level 4** (Multi-Step Deduction): Replace 4 internet puzzles (hats, knights/knaves, two-doors, 12-coins) with genuinely harder problems:
  - `logic-speed`: Harmonic mean trap (60/40 km/h → 48, not 50)
  - `logic-digit`: Three-digit constraint-satisfaction algebra (→ 194)
  - `logic-calendar`: 4-step temporal chain deduction (→ Sunday)
  - `logic-weighing`: 9-coin balance derivation (→ 2 weighings)
- **Level 5** (Advanced Reasoning): Replace 3 trivial/famous puzzles (pigeonhole, set intersection, snail) with:
  - `advanced-clock`: Continuous hour-hand motion at 3:15 (→ 7.5°)
  - `advanced-hanoi`: Tower of Hanoi recursive formula for 6 disks (→ 63)
  - `advanced-derangement`: Inclusion-exclusion probability for 4 letters (→ 3/8)
- Rename categories: "Math/IQ" → "Cognitive Reflection", "Logic/IQ/Mensa" → "Multi-Step Deduction" / "Advanced Reasoning"

## v0.2.5 — 2026-03-18

### Changed
- Replace short model aliases with full registry IDs in 12 tutorial Go files (`"flash"` → `"gemini-2.5-flash"`, `"haiku"` → `"claude-haiku-4-5-20251001"`, `"sonnet"` → `"claude-sonnet-4-6"`)
- Remove alias-related inline comments (e.g. `// alias — resolves to ...`)
- Remove "Short aliases … are also accepted" comment from config headers in tutorials 20 and 21

### Added
- **CLAUDE.md**: Rule — always use full model IDs, never short aliases (except tutorial 06 which demos `ResolveModelAlias`)

## v0.2.4 — 2026-03-18

### Changed
- Bump `rho/llm` dependency from v0.1.17 to v0.1.18 (all 22 modules) — fixes Mistral `max_completion_tokens` rejection (HTTP 422) for `mistral-small-2603`

### Fixed
- **21_cloud_ctl_tool_use/tests.yaml**: Add missing `"no matches"` to `empty_keywords` in `error-empty-search` test case — was causing false failures for models using that phrasing
- **.gitignore**: Add `*/config_*.yaml` pattern to exclude ad-hoc test configs from tracking

## v0.2.3 — 2026-03-18

### Changed
- Bump `rho/llm` dependency from v0.1.16 to v0.1.17 (all 22 modules)
- Bump Go directive from 1.26.0 to 1.26.1 (all 22 modules)
- Switch git origin from GitLab to GitHub; remove redundant `github` remote

### Added — New models in test configs
- **20_capability_test/config.yaml**:
  - Active: `gemini-3.1-flash-lite-preview`, `grok-4-fast-non-reasoning`, `mistral-small-2603`
  - Commented references: `gemini-2.0-flash`, `grok-4.20-beta`, `grok-4-fast-reasoning`, `grok-4-0709`, `gpt-5.4-nano`, `gpt-4.1-nano`, `llama-3.3-70b-versatile`, `deepseek-r1-distill-llama-70b`, `mistral-medium-latest`, `codestral-2508`, `devstral-2512`, `magistral-medium-2509`
  - New sections: OpenAI, Groq
- **21_cloud_ctl_tool_use/config.yaml**:
  - Active: `mistral-small-2603`
  - Commented references: `grok-4.20-beta-0309-non-reasoning`, `gpt-5.4-nano`, `mistral-small-2603`

### Added — Tutorial 06 updates
- New aliases demoed: `gpt`, `mistral-small`, `groq`, `codestral`
- New models in info queries: `gpt-5.4-nano`, `mistral-small-2603`
- New providers in default model section: `groq`, `mistral`

### Fixed
- **08_auth_pool_failover/main.go**: Replace stale `gpt-4o` with `gpt-4.1` (gpt-4o removed from registry)
- **06_cost_and_registry/main.go**: Replace stale `gpt-5.2` with `gpt-5.4` in provider detection

### Fixed — Report directory convention
- Change `report_dir` from `testdata` to `reports` in tutorials 20 and 21
- Generated test reports are no longer checked into git (`*/reports/` added to `.gitignore`)

## v0.2.2 — 2026-03-18

- GitHub migration cleanup for bds421/rho-llm-tutorial

## v0.2.1

- Remove `cl` dependency from tutorial 21, add parallelization
