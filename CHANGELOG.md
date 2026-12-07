# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- **Voice workflow example and end-to-end tests**
  ([#254](https://github.com/petal-labs/petalflow/issues/254)). Adds
  `examples/09_voice_workflow`: a voice DAG (audio → `speech_transcribe` →
  `llm_prompt` agent → `speech_synthesize`) hydrated entirely through the
  default live-node factory (speech nodes resolve from the provider
  credential alone), plus a simulated live voice session demo (turn
  lifecycle, typed event envelopes, and the tool bridge executing registry
  tools) — both deterministic and offline against an in-process simulated
  Iris provider. Ships a CLI-runnable `voice_workflow.graph.json`, optional
  live ElevenLabs synthesize→transcribe round trip (gated on
  `ELEVENLABS_API_KEY`), README walkthroughs, and CI tests: examples-module
  tests (demos, graph-definition validation, speech-capability hydration
  failure, cancelled-run commit-nothing) and deterministic mocked
  integration tests that load the example's graph definition through the
  default-factory hydration and runtime end to end, including a
  cancellation case.

- **Voice tool bridge: session events → PetalFlow tool orchestration**
  ([#253](https://github.com/petal-labs/petalflow/issues/253)). Connects
  voice session `tool_call` events to the existing tool registry execution
  with safe tool-call semantics: registry allowlist (unregistered tool names
  are answered with error results and never executed), bounded model-supplied
  arguments (size cap and JSON-object validation), the same `toolpolicy`
  evaluator gate as `ToolNode` (denials and approval requirements fail closed
  — voice sessions cannot pause for durable approvals), bounded concurrency
  and per-call timeouts, and error results that never wedge the event loop;
  result `CallID` correlations are preserved through
  `Session.SubmitToolResult`. Replay boundary specified and tested: session
  tool calls always execute live, never consult runtime replay mocks, and are
  not recorded into run replay captures. `ToolBridge.Serve` consumes the
  bounded event stream until the session ends or the context is cancelled and
  settles in-flight executions before returning. Deterministic mocked
  integration tests cover registry execution, allowlist fail-closed, policy
  rejection, timeouts, concurrency bounds, cancellation, and the replay
  boundary.

- **Session-oriented voice execution boundary**
  ([#252](https://github.com/petal-labs/petalflow/issues/252)). Adds the
  `voice` package — typed `voice.Session` handles for full-duplex real-time
  voice conversations, layered over the Iris voice session API
  (`iris/v2@v2.0.0`, iris #155/#156): session lifecycle separate from
  one-shot DAG nodes (sessions never enter the graph IR), typed
  `iriscore.VoiceEvent` envelopes reused verbatim over a bounded channel
  (sequence numbers, session/turn correlation, prompt-free privacy),
  monotonic turn IDs with per-turn cancellation contexts (supersede,
  complete, observe), and interrupt/cancel propagation converging on turn
  tracking (client cancel → Iris session interrupt + turn context + stale
  audio suppression via `ShouldPlayAudio`; provider barge-in via
  `ObserveEvent`; session close cancels turns and closes `Events`/`Err`
  promptly). `llmprovider.NewVoiceSessionStarter` resolves provider
  credentials through the standard hydration flow and discovers the
  `voice_session` capability at construction (errors never echo the API
  key). Deterministic mocked tests cover lifecycle, turn/turn-supersede,
  barge-in, stale-audio filtering, event correlation, terminal errors,
  cancellation, and concurrent close races (`-race`). Spec:
  `docs/voice-sessions.md`.

- **Hydration + credential resolution for ElevenLabs speech**
  ([#251](https://github.com/petal-labs/petalflow/issues/251)). Speech nodes
  (`speech_transcribe`, `speech_synthesize`) now hydrate through the default
  live-node factory without explicit wiring: `llmprovider` registers
  Iris-backed speech factories at init (`hydrate.RegisterDefaultSpeechFactories`),
  and `hydrate.NewLiveNodeFactory` falls back to them whenever the caller did
  not pass `WithSpeechRecognizerFactory`/`WithSpeechSynthesizerFactory`
  (explicit options still override). Credentials resolve through the standard
  provider flow — `~/.petalflow/config.json` (`providers.<name>.api_key`),
  `PETALFLOW_PROVIDER_<NAME>_API_KEY` env vars, and `--provider-key` flags.
  Both speech factories discover Iris speech capabilities on the resolved
  provider and wrap it in an Iris client (rate limiting, retry for in-memory
  audio / stream setup, default timeout, telemetry); unsupported capabilities
  and unresolved credentials fail hydration with a diagnosable error that
  never echoes the API key — missing credentials name all three resolution
  paths. Binaries that do not link `llmprovider` keep the previous behavior
  (explicit factories required). Deterministic mocked integration and CLI
  tests cover default-factory hydration, config-file credential resolution,
  unsupported-capability rejection, and secret non-leakage.

- **Typed `speech_synthesize` node with streaming artifact support**
  ([#250](https://github.com/petal-labs/petalflow/issues/250)). Adds a
  `speech_synthesize` graph node backed by the Iris 2.0 speech-synthesis
  capability (ElevenLabs TTS, iris #147/#148): envelope text is synthesized
  through a typed `nodes.SpeechSynthesizer` port — Iris providers that
  implement `iriscore.SpeechSynthesizer` satisfy it directly, so no provider
  speech logic is duplicated. Audio is committed as a bounded `audio`
  artifact (raw audio bytes never enter envelope vars; `output_var` holds the
  artifact ID, default cap 25 MiB, `max_bytes` overruns fail the node rather
  than truncating). `stream: true` uses Iris HTTP streaming synthesis: chunks
  are emitted as `node.output.delta` events and assembled into the single
  artifact. Cancellation mid-stream commits nothing; oversized or empty
  audio fails validation; synthesis retries and rate limiting stay with the
  Iris client. Registry ports: `input` (string) with `audio_id` (string),
  `audio_artifact` (artifact), and `stats` (object) outputs. Hydration
  validates config (`voice_id` required, `audio_format`, sample/bit rates,
  seed, bounds) at load time via `hydrate.WithSpeechSynthesizerFactory` +
  `llmprovider.NewSpeechSynthesizer` (capability discovery fails at
  construction). Deterministic mocked integration tests cover sync, streamed,
  hydrated-graph, failure, and cancellation paths; ElevenLabs live tests run
  when `ELEVENLABS_API_KEY` is set.

- **Typed `speech_transcribe` node and artifact ports**
  ([#249](https://github.com/petal-labs/petalflow/issues/249)). Adds a
  `speech_transcribe` graph node backed by the Iris 2.0 speech-recognition
  capability (ElevenLabs Scribe): typed audio input (`iriscore.AudioData`, an
  inline-bytes artifact, raw bytes, or base64 text on the envelope) is
  transcribed through a typed `nodes.SpeechRecognizer` port — Iris providers
  that implement `iriscore.SpeechRecognizer` satisfy it directly, so no
  provider speech logic is duplicated. The committed transcript is stored as
  an envelope variable, a `transcript` artifact (with language, duration,
  `is_final`, and word/segment counts in metadata), and a stats variable.
  Partial responses (`IsFinal=false`), malformed responses, and
  missing/unresolvable audio encodings fail validation instead of committing
  partial data; recognition retries and rate limiting stay with the Iris
  client, and cancellation surfaces as a context error with nothing committed.
  Registry ports: typed `audio` input, `transcript` (string),
  `transcript_artifact` (artifact), and `stats` (object) outputs. Hydration
  validates config (`audio_format`, `timestamps`, `num_speakers`,
  `temperature`, `max_bytes`, keyterms) at load time via
  `hydrate.WithSpeechRecognizerFactory` + `llmprovider.NewSpeechRecognizer`
  (capability discovery fails at construction). Deterministic mocked
  integration tests cover the runtime, hydration, failure, and cancellation
  paths; an ElevenLabs live test runs when `ELEVENLABS_API_KEY` is set.

### Fixed

- **Optional ElevenLabs live integration tests skip without a key.**
  `TestSpeechSynthesizeNode_ElevenLabsLive`,
  `TestSpeechSynthesizeNode_ElevenLabsLiveStream`, and
  `TestSpeechTranscribeNode_ElevenLabsLive` skip when `ELEVENLABS_API_KEY`
  is unset, including in CI, using the same optional-credential pattern as
  the Anthropic integration tests. They still run when the key is set.
  OpenAI integration tests remain required.

### Changed

- **Upgraded Iris to v2.0.0** (from v1.0.0), the first Iris release following
  Go semantic import versioning. The Iris module path moved to
  `github.com/petal-labs/iris/v2`, so the root, `irisadapter`, and `examples`
  modules now require `github.com/petal-labs/iris/v2 v2.0.0` and all Iris
  imports were rewritten to the `.../iris/v2/...` paths. PetalFlow's use of
  the Iris surface was otherwise unaffected by the 2.0.0 breaking changes:
  none of the removed provider model constants (deprecated OpenAI, Anthropic,
  Gemini, xAI, and Z.ai catalog entries) are referenced by PetalFlow code,
  and the new speech, real-time voice, and ElevenLabs capabilities are not
  claimed by `irisadapter` (see `docs/iris-compatibility.md`). The supported
  Iris floor documented in `docs/compatibility.md` is now `v2.0.x`.

## [1.2.0] - 2026-11-19

### Added

- **PetalTrace replay compatibility**
  ([#255](https://github.com/petal-labs/petalflow/pull/255), tests in
  [#256](https://github.com/petal-labs/petalflow/pull/256)). Adds the two
  execution endpoints used by PetalTrace's replay clients: `POST /api/execute`
  (live replay) and `POST /api/execute/hybrid` (hybrid replay, which replaces
  captured tool-node calls with recorded outputs). Hybrid replay's tool mocks
  are keyed by workflow tool-node ID, and `tool_mock_mode` accepts `all` or
  `none`; `all` requires a captured result for every tool node and fails
  closed rather than invoking a missing tool live. Replay metadata (parent
  run ID, trigger source, and tags) is emitted on run spans, and when
  `observability.petaltrace.capture_mode` is `full`, run spans include graph,
  input, and config snapshots with tool spans carrying captured outputs.
  Both endpoints share the daemon's normal authentication and body-size
  limits; see the new "PetalTrace Replay Compatibility" section in
  `docs/daemon-api.md`. Expands PetalTrace runtime contract coverage for the
  replay paths.

## [1.1.0] - 2026-11-18

### Security

- **Tool approvals bind to the exact action and arguments they approve**
  ([#246](https://github.com/petal-labs/petalflow/issues/246)). Approval
  requests, `approval.requested`/`approval.decided` events, and durable ledger
  entries now carry a canonical `arguments_digest` (`tool.ArgumentsDigest`).
  `ApprovalGrant` gains `Reference` and `ArgumentsDigest`, and the new
  `tool.ApprovalGrantForInvocation` matches only the exact invocation. Tool
  nodes claim each approval once through the new
  `runtime.ToolApprovalInvocationVerifier`. A resumed run whose rebuilt
  invocation differs from the approved one fails closed with
  `nodes.ErrToolApprovalMismatch`, and the approval is consumed. The tool
  service gate enforces bound grants. Legacy grants and pre-binding ledger
  records keep their previous matching, so existing workflows are unaffected.

## [1.0.0] - 2026-11-15

### Added

- **Signed release artifacts, SBOMs, and build provenance**
  ([#182](https://github.com/petal-labs/petalflow/issues/182)). Release binaries
  now ship with per-platform SPDX JSON SBOMs, allowlisted provenance manifests,
  keyless Sigstore bundles, preserved SHA-256 checksums, and GitHub build
  attestations. The workflow verifies every expected artifact and signature
  before publishing, uses reproducible build inputs, retains intermediate
  artifacts for seven days, and documents end-user verification commands.

- **PetalFlow 1.0 release and pre-1.0 upgrade documentation**
  ([#179](https://github.com/petal-labs/petalflow/issues/179)). The release
  guide now defines Go 1.25 prerequisites, the supported Iris contract,
  provider and PostgreSQL integration expectations, the release checklist,
  and rollback policy. The companion upgrade guide covers dependency,
  workflow schema, API/event, database, and MCP migration steps. CI and release
  workflows run documentation-contract tests that reject stale Go-version
  claims, missing compatibility commitments, and broken local guide links.

- **Sampling, event retention, and dropped-event observability with
  alert guidance**
  ([#228](https://github.com/petal-labs/petalflow/issues/228), part of
  [#176](https://github.com/petal-labs/petalflow/issues/176)). The
  operational policy layer over the telemetry wiring from #229/#230.
  Sampling: the OTEL_* bootstrap honors the standard
  `OTEL_TRACES_SAMPLER` / `OTEL_TRACES_SAMPLER_ARG` head-sampler
  variables (always_on, always_off, traceidratio, parentbased_*;
  invalid values rejected loudly; unset keeps the SDK default), and the
  PetalTrace adapter now resolves `sample_overrides` against its
  configured tags (highest matching override wins; overrides never
  reduce the base rate). Retention: a new `observability.events` config
  (`retention` age, `max_events_per_run` count bound, `prune_interval`)
  activates the previously-dormant store retention in `petalflow serve`
  for both SQLite and Postgres, with a background pruner and loud
  validation. Events now carry `tenant_id` (stamped by the runtime at
  emission, persisted in a new column with automatic migration of
  pre-tenant databases) and the stores expose tenant-scoped
  `PruneBefore` so a prune cannot affect other tenants. Dropped events:
  the drop-not-block semantics of bus subscriber buffers and runtime
  event channels are exported as the `petalflow.events.dropped` metric
  (bounded `source` dimension; always observed including zero for
  continuous rate series), wired in serve, with documented semantics
  and alert guidance (`rate(petalflow.events.dropped[5m]) > 0`).
  Sampling/retention/drop behavior is covered by tests; see the new
  "Event Retention", "Dropped Events and Alerting", and "Sampling"
  sections in `docs/operations.md`.

- **GenAI semconv alignment, serve telemetry wiring, and cross-context
  trace correlation**
  ([#227](https://github.com/petal-labs/petalflow/issues/227), part of
  [#176](https://github.com/petal-labs/petalflow/issues/176)). Spans and
  metrics follow the current OpenTelemetry GenAI semantic conventions and
  `petalflow serve` now emits run/node/provider/tool telemetry with full
  correlation. LLM spans are named `chat {model}` carrying
  `gen_ai.operation.name`, `gen_ai.provider.name` (the renamed
  `gen_ai.system`, emitted alongside as a deprecated alias),
  `gen_ai.response.id`, and `gen_ai.response.finish_reasons` (array, with
  the deprecated singular alias); tool.call/tool.result now create real
  child spans named after the tool with `gen_ai.tool.name` /
  `gen_ai.tool.description` (the tool.call event gained a
  `tool_description` metadata field) instead of span events. New
  `otel.SetupOTel` bootstraps OTLP/HTTP tracer and meter providers from
  standard `OTEL_*` environment variables with a documented no-op
  default (zero configuration installs nothing; unsupported exporter
  values are rejected loudly), and `petalflow serve` wires the tracing
  and metrics handlers plus the PetalTrace (traceflow) adapter when
  `observability.petaltrace` is configured — the adapter's capture
  ladder driving run event content capture. The serve `ClientFactory`
  wraps provider clients in `llmprovider.NewContextInstrumentedClient`,
  which resolves emitter, run/node identity, and capture policy per call
  from the runtime node context, so hydrated runs emit `llm.call`/
  `llm.response` events (metadata-only by default) and produce provider
  spans and GenAI metrics. Correlation: run.started events carry
  `tenant_id`; run spans attach tenant/workflow/schedule context; tool
  observations carry run/tenant correlation (metrics gain the bounded
  `tenant_id` dimension; transport-level tool spans join the run trace
  tree via the new span lookup). New GenAI metrics
  `gen_ai.client.token.usage` and `gen_ai.client.operation.duration`
  are recorded from LLM responses. Metric cardinality is now
  test-enforced: `run_id`, `node_id`, `schedule_id`, and
  `webhook_trigger_id` never appear on metric attributes (spans/events
  only); every dimension is bounded by deployment configuration or a
  fixed enum. See the rewritten "OpenTelemetry Signals" section in
  `docs/operations.md`.

- **Default-private events, spans, and persisted payloads with opt-in
  redacted capture**
  ([#226](https://github.com/petal-labs/petalflow/issues/226), part of
  [#176](https://github.com/petal-labs/petalflow/issues/176)). Runtime
  events, OpenTelemetry spans, persisted event rows, and replay fixtures
  are metadata by default: no prompt, completion, message, tool argument,
  or credential value leaves the process boundary unless content capture
  is explicitly opted in. A payload privacy classification
  (metadata/content/secret) lives in `runtime/privacy.go` and is applied
  at both the emission points (instrumented LLM client, llm/tool nodes,
  tracing handler, edge transfers) and the runtime's emit choke point, so
  the SQLite/Postgres event store, `GET /api/runs/{run_id}/events`, SSE
  streams, and OTel handlers inherit the same behavior with no separate
  redaction path. Content fields are replaced with shape descriptors
  (sizes, counts, key names per the audit-summary conventions); opt-in
  capture (`RunOptions.ContentCapture`, `server.ServerConfig.ContentCapture`,
  `LLMEventContext.Capture`, `otel.NewTracingHandlerWithCapture`) is
  size-bounded (16 KiB default per field) and passed through a redaction
  pass — a canonical credential scrubber (`security.ScrubSecrets`, now
  shared by the tool audit trail) plus sensitive-field masking. Failure
  events (`node.failed`, `run.finished`, `routing.fallback`, LLM errors)
  carry typed `error_code` values plus scrubbed messages, never raw
  provider/transport errors. The PetalTrace capture ladder now fails
  closed: `minimal` (metadata-only) is the default for
  `ParseCaptureMode`, `NewAdapterWithEndpoint`, and daemon config (an
  empty `capture_mode` resolves to minimal). Replay honors the same
  gates: recordings made without `replay.FullFidelityCapture()` carry no
  event-derived content and yield order-matched fixtures; the replayer
  itself captures at full fidelity internally for verification. See the
  "Event Privacy" section in `docs/operations.md`.

- **Per-node and per-run budget enforcement with hard cost ceilings**
  ([#207](https://github.com/petal-labs/petalflow/issues/207), part of
  [#174](https://github.com/petal-labs/petalflow/issues/174)). A new
  `budget` package accounts cumulative spend (tokens and USD) against
  ceilings in a concurrency-safe ledger: every provider dispatch checks the
  predicted spend before dispatch (rejecting predicted breaches with
  `budget.ErrBudgetExceeded` before any spend happens) and records actuals
  after. A run-scoped ledger travels on the node execution context
  (`runtime.RunOptions.BudgetLedger`, `budget.LedgerFromContext`) and is
  shared by all dispatch points — retries, parallel branches, and map
  fan-outs cannot multiply spend past a ceiling (race-tested); fallback
  chains check and record per target attempt and declare
  `budget.SelfRecorder` so accounting is never double-counted. `llm_prompt`
  nodes accept cumulative node ceilings (`max_total_tokens`,
  `max_cost_usd`); malformed (negative) budgets are rejected at hydration.
  Budget rejections emit a `budget.exceeded` run event naming the scope,
  gate, ceiling, and spent/projected values; cost-unknown models (#206)
  enforce via the token gate while the cost gate applies only to recorded
  actuals. See `docs/budget.md`.

- **Model cost metadata and preflight token estimates**
  ([#206](https://github.com/petal-labs/petalflow/issues/206), part of
  [#174](https://github.com/petal-labs/petalflow/issues/174)). The
  capability registry now resolves per-model prices (USD per 1M tokens)
  with the same defensive semantics as capabilities: configuration
  overrides (`providers.<name>.costs.<model>`) beat the bundled snapshot
  for known OpenAI/Anthropic models, negative prices are rejected with
  warnings, and unknown prices are explicitly "cost unknown" rather than
  silently zero. A new `llmprovider.CostEstimator` estimates prompt tokens
  before dispatch (~4 chars/token heuristic, pluggable counter for
  model-specific tokenizers) and computes input-side cost estimates;
  instrumentation carries the estimate on `llm.call` events
  (`estimated_input_tokens`, `estimated_cost_usd`) and actual usage plus
  computed-or-unknown cost on `llm.response` events under consistent field
  names, so tooling can diff estimate vs. actual per call. See
  `docs/capabilities.md`.

- **Ordered fallback chains and health-aware model routing**
  ([#205](https://github.com/petal-labs/petalflow/issues/205), part of
  [#174](https://github.com/petal-labs/petalflow/issues/174)). A new
  `routing` package routes model calls through ordered fallback chains:
  targets are skipped when their capabilities cannot serve the request
  (#204) or when they are in cooldown (health tracking with exponentially
  growing, capped cooldowns and recovery by probe — never permanent
  blacklisting), the target's model is authoritative when dispatched, and
  caller cancellation never triggers fallback. Every fallback is emitted as
  a `routing.fallback` run event and recorded on the response metadata
  (`routing_selected`, `routing_attempted`); the LLM node now attaches node
  and run identity to request metadata so client layers can attribute
  errors and events. `llm_prompt` nodes accept a `fallback_models` workflow
  config; malformed fallback entries and unconfigured providers are hard
  hydration errors so a misconfigured chain never silently shrinks.
  See `docs/routing.md`.

- **Provider/model capability discovery and preflight validation**
  ([#204](https://github.com/petal-labs/petalflow/issues/204), part of
  [#174](https://github.com/petal-labs/petalflow/issues/174)). A new
  `capability` package models provider/model features (tools, structured
  output, reasoning, multimodal input, embeddings, streaming) in a registry
  resolved as: configuration override → bundled conservative snapshot →
  provider default → fail-closed for unknown models. Requests imply their
  own requirements from their shape (tools, JSON schema, reasoning effort,
  non-text content parts), and validation now happens twice without any
  network call: at graph hydration (a node whose model cannot satisfy it
  fails at load, naming the node, model, and missing capability) and per
  request inside `llmprovider` (an unsupported combination fails before
  dispatch with `capability.ErrUnsupportedCapability` instead of an
  expensive provider call). Per-model capability overrides are configurable
  per provider (`providers.<name>.capabilities.<model>`, with `*` prefix
  patterns); malformed capability entries are skipped as warnings and
  unknown models fail closed with guidance rather than optimism. See
  `docs/capabilities.md`.

- **CI regression gates for quality, cost, and latency**
  ([#199](https://github.com/petal-labs/petalflow/issues/199), part of
  [#173](https://github.com/petal-labs/petalflow/issues/173)). `eval.Gates`
  enforces documented budgets on dataset runs — minimum pass rate, cost in
  USD, total tokens, average and p95 latency — and baseline-relative gates
  (pass-rate drop, cost increase, p95 latency increase) compared against
  the last accepted baseline report artifact. A relative `tolerance` margin
  absorbs flakiness: violations within tolerance are warnings, beyond it
  errors. Violations attribute the failure to the tripped gate and the
  metric that moved. A declarative policy file (`eval.LoadPolicy`) carries
  the grader list and gates together. A new `petalflow eval` CLI command
  runs a workflow against a dataset with the policy, writes result
  reports, compares against baselines, and exits non-zero on gate errors —
  the CI loop closes with `--update-baseline` as the documented path for
  accepting intentional changes. See `docs/eval.md`.

- **Evaluation harness: dataset runs, graders, and metrics**
  ([#198](https://github.com/petal-labs/petalflow/issues/198), part of
  [#173](https://github.com/petal-labs/petalflow/issues/173)). A new `eval`
  package runs a workflow against a dataset of cases (JSON format with
  inputs, variables, expectations, metadata, and tags) and grades every
  case. The `eval.Grader` interface is deliberately small so external
  graders — such as an LLM-as-judge — can be implemented outside the
  PetalFlow tree; built-ins cover exact/expected-value equality (canonical
  JSON comparison, decode-type agnostic), substring, regex, JSON Schema
  validation, and numeric thresholds. The batch runner runs cases through a
  pluggable `eval.CaseRunner` (built-in `RuntimeCaseRunner` for live runs;
  implement one over `replay.Replayer` for offline replay) with bounded
  concurrency and per-case failure isolation. Every case records duration
  and token usage captured from `llm.response` events; aggregates report
  pass rate, total tokens/cost, and average/p50/p95 latency. Results are
  written as machine-readable JSON reports for baseline diffing, with a
  content-free summary for logs and CI. See `docs/eval.md`.

- **Deterministic fixture playback and offline replay**
  ([#197](https://github.com/petal-labs/petalflow/issues/197), part of
  [#173](https://github.com/petal-labs/petalflow/issues/173)). Building on
  the replay capture format (#196), full-fidelity recordings now double as
  fixture stores: `replay.NewFixtureStore` derives deterministic LLM and
  tool fixtures, `replay.NewFixtureLLMClient` / `replay.FixtureTool` /
  `replay.ReplayToolRegistry` replay recorded interactions with input
  fingerprint matching (recorded-order matching for redacted recordings,
  single-consumption semantics for loops and parallel branches), and
  explicit mismatch policies (`fail` by default — replay never silently
  invokes live systems — or `live` fallback). A node-level
  `core.ReplayAware` marker marks `webhook_call`, `webhook_trigger`, and
  `human` as non-replayable; the `replay.Replayer` offline runner fails on
  them by default or substitutes their recorded output envelopes
  (`ReplayNonReplayableStub`), never silently invoking them. Replay runs
  with a frozen clock (deterministic zero elapsed), no node timeouts, and
  concurrency-safe fixture consumption for parallel maps; human gates
  resolve to their recorded decisions offline. `replay.Verify` diffs the
  replay's own full-fidelity recording against the original — node
  sequence, outputs, LLM interactions, tool results, and terminal status —
  for CI regression checking. See `docs/replay.md`.

- **Replay capture format and redaction policy engine**
  ([#196](https://github.com/petal-labs/petalflow/issues/196), part of
  [#173](https://github.com/petal-labs/petalflow/issues/173)). A new
  `replay` package defines a versioned, validated recording format for
  workflow runs — graph definition and inputs, per-node envelope input and
  output snapshots, model calls with usage/latency, and tool invocations —
  written by an observational `replay.Capture` layer that implements both
  `runtime.EventHandler` and the new `runtime.NodeRecorder` hook (invoked
  from the single node execution choke point for sequential and parallel
  paths) without altering execution semantics. Redaction is default-deny:
  prompts, outputs, tool data, and artifact contents are replaced with a
  placeholder as they are captured, credential-shaped strings are scrubbed
  from everything kept, and full-fidelity capture for offline fixture
  replay is an explicit `AllowAllPolicy` opt-out with granular include
  flags and field-level overrides. Recordings load back with schema
  validation (`replay.Load`, `ErrInvalidRecording`) and summarize to
  content-free one-liners for logs and CI output. See `docs/replay.md`.

- **Memory and context management integration**
  ([#172](https://github.com/petal-labs/petalflow/issues/172)). A new
  `memory` package defines a dependency-free pluggable
  `memory.Provider` contract (retrieval + write) that external backends —
  such as a Cortex adapter — implement and verify with the
  `memory/memorytest` conformance suite without importing PetalFlow
  internals. Workflows address memory by validated session, thread,
  namespace, tenant, and run identifiers, propagated via
  `RunOptions.MemoryScope` (or per-node template overrides) and
  `runtime.ScopeFromContext`. A new `memory` node retrieves context or
  writes envelope content, enforcing token-aware context and retrieval
  budgets (`memory.ContextBudget`, default ~4 chars/token estimator, custom
  `memory.TokenCounter` supported) through a pluggable `memory.Compactor`
  hook whose default truncation strategy keeps ranked documents and trims
  overflow. Reads, writes, and assembly emit `memory.read`,
  `memory.write`, and `context.assembled` events that are content-free by
  default so memory stays observable without storing sensitive content.
  Providers unavailable backends by wrapping `memory.ErrUnavailable`; nodes
  react per an explicit `OnUnavailable` policy (`fail` by default, or
  `skip` to continue without memory). `llm.response` events now report
  `cache_read_tokens` / `cache_creation_tokens` when providers surface
  prompt-cache activity, and `core` token usage types carry the
  corresponding fields. See `docs/memory.md`.

- **Asynchronous run jobs and distributed schedule coordination**
  ([#171](https://github.com/petal-labs/petalflow/issues/171)). Run
  submission no longer requires holding an HTTP request open:
  `POST /api/workflows/{id}/run` with `options.async=true` returns `202`
  immediately with the run ID, and a background worker pool executes the
  run with durable lease ownership — the job ID is the durable run ID, so
  polling (`GET /api/runs/{run_id}`, now including queued/attempt state),
  event streaming, cancel, and retry work uniformly before, during, and
  after execution. Workers renew their lease while executing and poll for
  cancel requests raised on any replica; expired leases (crashed workers)
  are reclaimed automatically from the last checkpoint. Failed attempts
  retry with exponential backoff and dead-letter after the attempt budget
  (`POST /api/runs/{run_id}/retry` requeues terminal jobs), deterministic
  client errors dead-letter immediately, and terminal jobs are pruned by
  a retention policy (paused/human-input jobs excluded). The workflow
  scheduler now claims due schedules with a durable database lease instead
  of process-local overlap maps, so two replicas sharing a store can never
  execute the same due schedule concurrently; it also honors its `Start`
  context, drains in-flight runs on `Stop`, coalesces missed runs into a
  single backfill execution, and dead-letters schedules after repeated
  consecutive failures. New flags: `--run-worker-poll`,
  `--run-worker-concurrency`, `--run-worker-lease`,
  `--run-job-max-attempts`, `--run-job-retention`. SQLite stores now
  configure per-connection `busy_timeout` and `BEGIN IMMEDIATE`
  transactions so concurrent workers and schedulers queue for the write
  lock instead of failing with `SQLITE_BUSY`.

### Changed

- **MCP Streamable HTTP transport with OAuth 2.1-compatible authorization**
  ([#170](https://github.com/petal-labs/petalflow/issues/170)). A new
  `streamable_http` MCP mode implements the current MCP transport
  specification: POST-based JSON-RPC with `Mcp-Session-Id` session handling,
  SSE response streams, server-to-client delivery over a GET stream with
  `Last-Event-ID` resumption, and transparent session re-initialization when
  a server expires a session. HTTP MCP endpoints support bearer-token
  authorization (`auth.token_ref` referencing a sensitive config field) and
  an OAuth 2.1-compatible client credentials flow with automatic protected
  resource / authorization server metadata discovery (RFC 9728 / RFC 8414)
  and expiry-aware token refresh. Unauthorized and insufficient-scope
  failures are terminal and surface as `UNAUTHORIZED` / `FORBIDDEN` tool
  errors; expired sessions are recovered or reported as unambiguous
  `TRANSPORT_FAILURE`. MCP HTTP endpoints are now validated against the
  outbound egress (SSRF) policy, endpoint URLs must not embed credentials,
  and transport headers, auth references, and endpoint query strings are
  redacted in daemon API responses and events. The legacy `sse` mode remains
  supported for existing registrations and now receives the same header
  injection, egress validation, and authorization plumbing; see
  `docs/mcp-overlay.md` for migration guidance.

### Changed

- **Upgraded Iris to v1.0.0** (from v0.17.0), the first stable Iris release.
  PetalFlow's use of the Iris surface was unaffected by most of the 1.0.0
  breaking changes: the `Conversation`/`Memory` context requirement, the
  `iris/testing` to `iris/iristest` package move, and the CLI entrypoint move
  are all unused here, and the `core.Tool` `Schema() ToolSchema` contract is
  already satisfied because `tools.ToolSchema` is an alias of the `core` type.
- **Minimum Go version is now 1.25.0**, raised from 1.24.0 across the root,
  `irisadapter`, and `examples` modules to match the floor Iris v1.0.0 requires.
  The CI, integration, and release workflows were bumped from Go 1.24 to 1.25 so
  they can still build the modules. The pinned golangci-lint was raised from
  v2.0.2 to v2.9.0 for the same reason: the v2.0.2 release binary is built with
  Go 1.24 and refuses to load a module targeting Go 1.25, failing with "the Go
  language version (go1.24) used to build golangci-lint is lower than the
  targeted Go version". v2.9.0 is the first release whose binary is built with a
  Go toolchain new enough to lint this module.
- **Migrated off the deprecated Iris `providers` re-export layer.**
  `llmprovider` now takes `core.Provider` directly (imported as `iriscore`,
  matching the existing convention in `llmprovider/adapter.go`) instead of the
  frozen `providers.Provider` alias. The `providers.Create` registry call is
  retained, as the Iris registry API is explicitly not deprecated.

### Removed

- **Editor/plugin JSON schema artifacts** `schemas/agent-workflow/v1.json` and
  `schemas/graph-workflow/v1.json`, along with the README reference to them. No
  PetalFlow code consumed these files; they were published solely for external
  editor tooling, and the VS Code extension that was their only known consumer
  is no longer being developed. Workflow validation is unaffected: it runs
  through the Go validators in `graph` and `agent`, not these artifacts, and the
  `schema_version` semantics they described are unchanged.

## [0.4.0] - 2026-08-03

### Fixed

- **Node panics no longer crash the runtime or daemon.** A panic in any node's
  `Run` method (including custom `FuncNode`s and tools) is now recovered and
  converted into a node error that flows through the normal fail /
  continue-on-error path. Previously an unrecovered panic terminated the whole
  process, taking down every concurrent run in the daemon; in parallel mode the
  panic occurred in a worker goroutine the caller could not recover at all.
  Recovery is applied at the single `executeNode` choke point, so it covers both
  sequential and parallel execution. Panics are detectable with
  `errors.Is(err, runtime.ErrNodePanic)`, and the recovered stack trace is
  attached to the `node.failed` event as `panic_stack`.
- **Node errors are now surfaced to callers.** The `EnvelopeJSON` wire contract
  (used by `petalflow run --format json` and the daemon HTTP API) previously
  dropped the envelope's recorded node errors entirely, so runs that continued
  past a failed node returned a success-looking result with no trace of the
  failure. `EnvelopeJSON` now includes an `errors` array, and the `pretty` CLI
  output prints an `Errors` section.
- **Webhook calls can no longer hang or exhaust memory.** The `webhook_call`
  node now applies a default 30s timeout when none is configured (previously an
  unset timeout meant no timeout at all, so a stalled endpoint hung the run),
  and bounds the response body read with a default 10 MiB limit
  (`max_response_bytes`), returning an error instead of reading unbounded data.
- **Streaming LLM calls honor context on a stalled provider.** The Iris
  streaming adapter and the LLM node's stream consumer now select on
  `ctx.Done()` while awaiting chunks, so a provider that stalls mid-stream
  (never sends, never closes the channel) no longer hangs the run or leaks a
  goroutine; a terminal error chunk is delivered and the stream is closed.
- **`Envelope.Clone()` now deep-copies nested state.** Clone previously
  shallow-copied `Vars` values and the `Meta`/`Bytes`/`Details` fields of
  artifacts, messages, and node errors, so parallel branches (and nodes
  abandoned on timeout) shared backing maps and slices — a latent data race and
  cross-branch corruption. Clone now deep-copies JSON-like values
  (`map[string]any`, `[]any`, `[]byte`) throughout, giving each branch fully
  independent state. This completes the abandoned-node isolation added with
  `NodeTimeout`. `Input` and non-JSON-like values remain copied by reference and
  must be treated as read-only across branches.
- **Daemon HTTP server no longer severs SSE streams or leaks streaming handlers.**
  The server's `WriteTimeout` applied to the whole response, so it terminated
  long-lived Server-Sent Events streams mid-run; the SSE handlers now clear the
  per-connection write deadline (via `http.ResponseController`) so streams are
  not cut off. The non-subscription streaming path blocked on the run's done
  channel with no context handling, leaking the handler when a client
  disconnected or the run timed out; it now selects on the request context and
  emits heartbeats like the subscription path.
- **Structured LLM output is no longer silently downgraded to text.** When an
  LLM node has a `JSONSchema`, it previously stored the model's raw text under
  the output key whenever the response failed to parse as JSON — so downstream
  nodes expecting a JSON object silently received a string. The streaming path
  ignored `JSONSchema` entirely and always stored text. Both paths now require a
  valid JSON object when a schema is configured, parsing the output and
  returning an error (surfaced through the node error path) instead of storing a
  wrong-typed value. Note: this validates that the output is a JSON object, not
  full JSON Schema conformance.
- **`MemBus` now deregisters subscriptions on close.** Closing a subscription
  previously only closed its channel; the subscription stayed registered on the
  bus forever. In a long-running daemon every SSE client and run subscription
  accumulated without bound, leaking memory and making each `Publish` iterate an
  ever-growing list of dead subscriptions. Closing a subscription now removes it
  from the bus (deleting empty per-run entries), with lock ordering that avoids
  deadlocking against concurrent `Publish`.
- **Tool-call argument handling no longer corrupts silently.** The Iris adapter
  swallowed the error when a model returned tool-call arguments that were not
  valid JSON (running the tool with empty args) and coerced any unrecognized
  message role to `user`; both now return an error. Tool nodes gained an opt-in
  `RequiredArgs` (config `required_args`): if a required argument does not
  resolve from the envelope, the node returns an error instead of invoking the
  tool with missing arguments.
- **Tool-subsystem HTTP probes are now bounded by a timeout.** The MCP health
  probe, the `http_fetch` builtin, the reachability checker (`CheckHTTP`), and
  the MCP SSE transport used `http.DefaultClient`, which has no overall timeout,
  so a stalled endpoint could hang a tool call or block the (sequential) health
  loop indefinitely. They now use timeout-bounded clients (the health probe
  honors the overlay's configured timeout).
- **Parallel runs now return a deterministic result envelope.** With
  `Concurrency > 1`, the runtime returned whichever branch finished last, so a
  graph with multiple non-merged leaf nodes produced a nondeterministic result.
  The result is now the completed envelope of the last sink node in
  node-insertion order, independent of scheduling.
- **Hand-built envelopes with a nil `Vars` map are normalized before a run**, so
  a node that writes directly to `env.Vars` no longer panics when a caller
  passes `&Envelope{}` instead of using `NewEnvelope()`.
- **`graph.TopologicalSort` is now deterministic.** It seeded its work queue
  from map iteration order; it now seeds in node-insertion order.
- **Events are delivered in monotonic sequence order under concurrency.** In
  parallel mode, workers could assign sequence numbers and then deliver out of
  order, which also caused the SSE stream to silently drop a later-arriving
  lower-sequence event via its dedup high-water mark. Event emission is now
  serialized, so subscribers and the `EventHandler` observe events in `Seq`
  order and the `EventHandler` is never invoked concurrently (it should be fast
  and non-blocking). Dropped events are now observable: `BasicRuntime.DroppedEvents()`
  counts events discarded when the `Events()` channel is full, and
  `Subscription.Dropped()` counts per-subscriber buffer overflows.

### Added

- **Unknown fields in workflow files are no longer silently ignored.** Loading a
  graph definition, an agent/task workflow, or the provider config file now
  rejects unknown structural fields (`DisallowUnknownFields`), so a typo like
  `nodez` or a misspelled node field fails at load time instead of being
  dropped. Unknown keys inside a node's freeform `config` are reported as
  non-fatal `GR-020` validation warnings (via a per-type recognized-key set in
  the registry), so a typo like `timout` surfaces without rejecting workflows
  when a type's key set is incomplete. This surfaced and fixed a latent bug in
  the `06_cli_workflow` greeting example (it used `output_key` and no transform
  type; now `transform: template` + `output_var`).
- **Per-node timeout (`RunOptions.NodeTimeout`, CLI `--node-timeout`).** When
  set, each node runs with a deadline and the runtime returns as soon as the
  deadline or the parent context fires, even if the node itself ignores
  cancellation. Previously a node that ignored its context could hang a run
  indefinitely — the run-level timeout could never fire because the node call
  never returned. Nodes run on a cloned envelope so a node abandoned on timeout
  cannot corrupt the envelope the caller proceeds with. Defaults to 0 (disabled),
  preserving the original inline execution when unset.
- **HTTP server hardening timeouts.** The daemon now sets `ReadHeaderTimeout`
  (default 10s, Slowloris protection) and `IdleTimeout` (default 120s) via new
  `--read-header-timeout` and `--idle-timeout` flags.

### Changed

- Upgraded Iris dependency from v0.15.0 to v0.17.0.
- **Completed the `EnvelopeJSON` wire contract.** Added `input`, per-message and
  per-artifact `meta`, and trace `parent_id`/`span_id`, which were previously
  discarded during serialization.
- **Structured LLM output is now validated for full JSON Schema conformance.**
  Previously a configured `JSONSchema` only required the output to be a JSON
  object; it now validates the output against the schema (required fields,
  types, enums, patterns, nested schemas, etc.) and returns an error on
  non-conformance. Validation is on by default whenever a `JSONSchema` is set.
  Adds a dependency on `github.com/santhosh-tekuri/jsonschema/v6`.
- **BREAKING: unified error handling on the runtime.** Nodes now always return
  their error; the runtime alone decides whether to fail the run or record the
  error and continue, via `RunOptions.ContinueOnError`. Removed the per-node
  self-handling policies that made this inconsistent: `ToolNodeConfig.OnError`,
  `WebhookCallNodeConfig.ErrorPolicy` / the `WebhookCallErrorPolicy` type, the
  `core.ErrorPolicy` type and its constants, and their `petalflow.*` re-exports.
  A failing tool or webhook node no longer returns a success envelope with
  `<output>_error` / `ok:false` result vars — it returns an error like every
  other node. The `error_policy` field in webhook `webhook_call` graph JSON is
  now ignored. Migration: to continue past a failed node, set
  `RunOptions.ContinueOnError` (or the equivalent workflow option) instead of a
  per-node policy; the error is recorded on the envelope's `errors` array.

## [0.3.0] - 2026-07-31

### Added

- **PostgreSQL persistence backends**: Optional Postgres storage alongside SQLite
  - Event store, workflow/schedule store, and tool registration store backends
  - CLI selects SQLite or Postgres automatically by DSN scheme
  - Shared `sqldialect` placeholder-rebind helper and a registration codec shared between stores
- **Event bus and streaming subsystem**
  - `EventBus` interface with in-memory (`MemBus`) implementation
  - `EventStore` interface with in-memory and `SQLiteEventStore` (WAL mode, retention pruning) backends
  - `StoreSubscriber` for event persistence and `ThrottledEmitter` for delta event coalescing
  - Monotonic per-run sequence generation and correlation fields on events
  - Dot-delimited event kinds and new lifecycle event types
- **Server-Sent Events (SSE)**: SSE handler with replay and live subscription
- **LLM streaming**
  - `StreamingLLMClient` interface and `StreamChunk` type
  - `petalflow run --stream` streaming output
  - `CompleteStream` streaming via the Iris adapter with delta event emission
- **Observability**
  - PetalTrace integration support
  - OpenTelemetry `TracingHandler` (event-to-span), `MetricsHandler` (event-to-metric), and `EnrichEmitter` for trace-context propagation
- **Webhook nodes**: Webhook node implementations with accompanying examples
- **Workflow scheduling**: UTC cron-based workflow scheduling
- **Schema versioning**: Semver `schema_version` with kind normalization and CLI/daemon coverage
- **Live node execution**: Real LLM calls, merge/human/tool node instantiation, and non-LLM node hydration wired into `petalflow run`
- **Testing**: OpenAI integration tests with a daily CI workflow and extensive daemon API / workflow lifecycle e2e coverage

### Changed

- Upgraded Iris dependency from v0.11.0 to v0.15.0
- Adopted SQLite-only persistence defaults before adding optional Postgres backends
- Refactored CLI run, server streaming, sequential runtime, and stdio adapter flows into focused helpers to reduce complexity
- Updated model names in examples to realistic current values
- Rewrote README and documentation guides; added a contributing guide

### Fixed

- Registry-aware graph validation and fail-fast handling for unsupported node hydration
- Deterministic compile ordering for edges and custom strategies
- Context cancellation handling after the stream chunk loop in the Iris adapter
- Import cycle in graph tests and duplicate provider imports
- Provider base URL wiring with multi-module CI enforcement
- gosec SQL formatting findings and golangci-lint CI failures

## [0.2.0] - 2026-02-06

### Added

- **Iris v0.11.0 Tool Features**: Full support for multi-turn tool use workflows
  - `LLMToolResult` type for representing tool execution results
  - `LLMReasoningOutput` type for capturing model reasoning output
  - `LLMMessage.ToolCalls` field for assistant messages with pending tool calls
  - `LLMMessage.ToolResults` field for tool result messages
  - `LLMRequest.Instructions` field for Responses API style prompts
  - `LLMResponse.Reasoning` field for reasoning output from supported models
  - `LLMResponse.Status` field for response completion tracking

- **Subpackage Organization**: Reorganized codebase into logical subpackages
  - `core/` - foundational types, interfaces, and envelope
  - `graph/` - graph and builder implementations
  - `runtime/` - execution runtime and event system
  - `nodes/` - all node implementations
  - Root `petalflow.go` provides backward-compatible re-exports

- **CI/CD Pipeline**: GitHub Actions workflow with lint, test, build, and security scanning
- **Test Coverage**: Increased sink_node test coverage from 50% to 95%
- **Documentation**: Added README and example workflows

### Changed

- Upgraded Iris dependency from v0.10.0 to v0.11.0
- Removed local replace directive for Iris (now using published module)

### Fixed

- CI workflow errors for golangci-lint v2 configuration
- gosec security scanner findings

## [0.1.0] - 2026-02-02

### Added

- Initial release of PetalFlow
- Core types: Envelope, Message, Artifact, TraceInfo
- Node implementations: LLM, Tool, Router, Merge, Map, Filter, Transform, Gate, Cache, Guardian, Human, Sink
- Graph builder with fluent API
- Runtime with event system and step-through debugging
- Iris adapter for provider integration
- Example workflows demonstrating key features
