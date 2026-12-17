# rho/llm Tutorial Suite

Tutorial suite release: **v0.4.0**.

Welcome to the **rho/llm Tutorial Suite**! This directory contains a comprehensive guide to mastering the `rho/llm` library—a production-grade Go wrapper for Large Language Models (LLMs) featuring built-in streaming, multi-key failover, and agentic workflows.

## Overview

The `rho/llm` library provides a unified interface for interacting with various LLM providers, including:
- **Cloud:** Anthropic (Claude), Google (Gemini), OpenAI, Groq, Mistral, xAI, Perplexity.
- **Local:** Ollama, vLLM, LM Studio.

This suite contains **31 tutorials and test suites**, plus a root demo (32 Go modules), using **rho-llm v0.21.1**.

The library source is at [github.com/bds421/rho-llm](https://github.com/bds421/rho-llm).

## Repository Structure

The tutorials are organized by complexity and feature set:

| # | Topic | Key Concepts |
|---|-------|--------------|
| [01-02](./01_basic) | Core Basics | Complete & Stream APIs, Roles, Tokens. |
| [03-04](./03_tool_use) | Agency & Logic | **Tool Use** (Function Calling) & **Extended Thinking** (Reasoning). |
| [05-07](./05_error_handling) | Production Readiness | Error Classification, Backoff, Cost Estimation, Logging Middleware. |
| [08-10](./08_auth_pool_failover) | Advanced Flows | Multi-key Failover, System Prompts, Multi-turn Chat, Streaming Tools. |
| [11-13](./11_stream_abort_and_errors) | Reliability | Abort Control, Request Overrides, Deep Registry Inspection. |
| [14-15](./14_provider_helpers) | Ecosystem | Provider Presets, No-Auth detection, Multi-provider comparisons, Thinking/Reasoning content, live integration tests. |
| [16-18](./16_pool_deep_dive) | Internals | AuthPool mechanisms, Named Error Constructors, Content Model (Multimodal, Image/Vision), live vision integration tests. |
| [19](./19_stress_tests) | Validation | Concurrent Stress Tests, Race-condition validation, Performance Benchmarks. |
| [20](./20_capability_test) | Capability Testing | Multi-model regression matrix, YAML-driven test cases (L1 factual → L5 epistemic logic/clock trisection), multi-language (EN/DE/ES), `-config` and `-short` flags, report generation. |
| [21](./21_cloud_ctl_tool_use) | Tool Use Benchmark | Live model tool-use loop with mocked tool responses, YAML-driven multi-model test matrix, parallel-by-provider execution, markdown report generation. |
| [22](./22_cloud_ctl_http_tool_use) | HTTP Tool Use Benchmark | Live model tool-use loop against a running cloud-ctl HTTP server. |
| [23](./23_food_nutrition_vision) | Food-photo Nutrition Evaluation | Vision, forced structured tool results, reference error metrics, Nutrition5k and SNAPMe evaluation guidance; offline unit tests. |
| [24](./24_speech_to_text) | Speech-to-Text Compare | Browser recording sent in parallel to Google (Gemini Transcribe 1, Gemini 3.5 Transcribe, Flash Lite), OpenAI (gpt-transcribe, gpt-4o-mini-transcribe) and xAI (Grok) via `TranscribeAudio`; vocabulary biasing, latency, cost and word error rate side by side; offline break tests, a `gemini-transcribe-1` wire test and a gated live test. |
| [25](./25_drift_canary) | Drift Canary | Detect a nerfed, quantized or rerouted model API: seeded tasks with exact checkers (intent understanding from real agent sessions, agentic record work, quantization-sensitive precision), JSONL run logs with served model/tokens/latency/refusals, paired McNemar/Fisher comparison against a baseline; offline tests. |
| [26](./26_documents) | PDF Documents | `ContentDocument` on every protocol: Anthropic `document`, Gemini `inlineData`, Responses `input_file`, OpenAI-compatible `file` / Mistral `document_url`, xAI refused before the request; offline wire tests and gated live tests. |
| [27](./27_message_threads) | Message Threads | Anthropic message threads through `Session` + `WithMessageThreads()`: delta-only turns, every fallback (expired, already continued, unsupported), `Request.Thread`, `ThreadErrorCode`; fake-server tests and a gated live test. |
| [28](./28_gemini_frontier) | Gemini 4 & Interactions | Gemini 4 thinking levels (`xhigh`, `minimal`→`low`), caching refusal, long decode across continuation hops, new finish reasons, sampling-key refusal, the retired IDs Google routes elsewhere (2.5 Pro/Flash, 4 Argon), the opt-in `gemini-interactions` preset; fake-server tests and gated live tests. |
| [29](./29_perplexity_agent) | Perplexity Presets | Sonar (`perplexity`, unchanged) vs the opt-in Agent API (`perplexity-agent`, Responses dialect), separate catalogs, cache-read pricing, Responses stream hardening; offline tests (Agent API shapes are from the docs, not live-verified). |
| [30](./30_tool_search) | Tool Search | Anthropic deferred tools: the whole catalog with `DeferLoading`, a custom `find_tools` search answering with `NewToolReference`, the `CapabilityToolSearch` check, `ValidateToolSearch`, the refusal on every other provider and the portable fallback (a growing tools array); fake-server tests and gated live tests. |
| [31](./31_input_drop) | Dropped Input | `ErrInputDropped`: OpenAI Responses completes a turn whose large input it discarded; the usage-vs-text check, `IsContextLength`/not retryable, `RequestTextRunes`, `CheckInputNotDropped`; hostile offline tests (exact threshold, runes not bytes, cache reads, pooled retries, overflow) and a gated live test. |

## Getting Started

### Prerequisites
- Go 1.27.3+
- API Keys for Gemini, Anthropic, or OpenAI (optional if using [Ollama](https://ollama.com))

### Environment Setup
Create a `.env` file in the repository root (or export the variables):
```bash
GEMINI_API_KEY=your_key_here
ANTHROPIC_API_KEY=your_key_here
```

### Running a Tutorial
Tutorials 01–18 are standalone Go programs. Export the environment variables, change to the tutorial's directory, and run it:
```bash
cd 01_basic
go run main.go
```

### Offline Verification

`make build-all` compiles all 32 modules, including test binaries, without running them. `make vet-all` checks every module. `make test-all` also runs tutorial 19's mock-based stress tests and the offline tests of tutorials 23, 24, 25 and 26–31 with the race detector; it does not call any provider. `make test-features-live` adds the live tests of tutorials 26–31 (each skips when its API key is missing). Tutorial 23's CLI explicitly sends the selected image to a provider when run, and tutorial 24's page sends each recording to every configured provider; their tests do not.

Tutorials 20–22 are live benchmarks. Tutorial 20's `-short` flag only reduces the language matrix; it still calls models. Tutorial 21 mocks tools, not model responses. Tutorial 22 also requires a running cloud-ctl HTTP server. Run these suites explicitly when their services and credentials are configured.

## Documentation & Reports

- **[Historical QA Report](./REPORT.md)**: Includes an earlier API coverage cross-reference, tutorial execution logs, and tracked bug reports; it is not a coverage audit of v0.20.0.
- **[Stress Test Details](./19_stress_tests)**: Deep dive into the 49+ tests that ensure library stability.
- **[Capability Test Reports](./20_capability_test/reports)**: Multi-model regression results across reasoning and formatting tasks (generated locally, not checked in).

## Changelog

See [CHANGELOG.md](./CHANGELOG.md) for version history.

## Stability
Tutorial 19 exercises `AuthPool` and `PooledClient` with mocks and Go's `-race` detector. Offline checks verify compilation and mock behavior; live model behavior requires the opt-in integration tests and benchmarks.
