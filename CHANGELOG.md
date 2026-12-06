# Changelog

All notable changes to `soothe-client-go` are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.4.26] - 2026-12-06

### Added
- `SendFollowOnConfirm` / `SendFollowOnDismiss` on `Client` and `DaemonSession` for the `loop_follow_on` wire signal (confirm a parked goal follow-on in agent or plan mode, or dismiss it).
- `ToolBudgetExhausted` step completion reason constant and event constants for wired-subagent lifecycle, intent classification, and clarification relay.

### Changed
- Card patches accept `step_context_pct`, `step_reason`, `cognition_plan_last_message`, and step retry/recovery fields; `soothe.card.updated` / `soothe.card.finalized` now route by the envelope `card_id` and ignore non-updatable identity fields.
- `ClientVersion` bumped to `0.4.26`.

## [0.4.25] - 2026-12-06

### Changed
- Fix version bump for dependency sync with the host; all tests verified green post-sync.
- `ClientVersion` bumped to `0.4.25`.

## [0.4.24] - 2026-12-06

### Changed
- Wire-golden fixture refreshed with the host's new optional card fields: `step_context_pct` (thread context-window fraction), `cognition_plan_last_message` (step-completion last agent message), and `step_reason` (`tool_budget_exhausted` diagnostic) on `STEP_PROGRESS`/`COGNITION_REASON` cards; fixture sha256 pin updated.
- `ClientVersion` bumped to `0.4.24`.

## [0.4.23] - 2026-11-27

- `ClientVersion` bumped to `0.4.23` (no functional changes).

## [0.4.22] - 2026-11-24

### Changed
- Wire-golden fixture refreshed with the host's optional step retry/recovery fields (`step_retry_attempt`, `step_retry_max`, `step_recovered`, `step_prior_tool_calls`, `step_prior_duration_ms` on `STEP_PROGRESS`); fixture sha256 pin updated.
- `ClientVersion` bumped to `0.4.22`.

## [0.4.21] - 2026-10-18

### Added
- Wire-golden contract test: every case of the host `tests/wire_fixtures/wire_golden.json` fixture is decoded through the client codec (split → decode → expand) with the fixture sha256 pinned in the test

### Changed
- Adapt to host soothe v1.2.0 wire surface:
  - `DecodeMessage` decodes bare JSON-array batch frames, decoding each element for expansion (arrays previously failed unmarshal and frames were silently dropped)
  - `LoopSubscribe` sends the daemon-read `wire_tier` param (quiet → `"compact"`, else `"full"`) instead of the ignored `verbosity` param
  - Verbosity tiers collapsed to nano 2.0's binary model (`TierNormal`=1 / `TierInternal`=99); the quiet/normal/debug knob maps to `wire_tier` via the new `WireTierForVerbosity`, and `ShouldShow` takes only the tier
  - Thinking-step allowlist pruned to host-produced types (`soothe.cognition.strange_loop.step.started/queued/completed`, `replay_complete`, plan/goal/tool milestones)
  - Tool event constants repointed to host names: `EventToolStarted` / `EventToolCompleted` are now `soothe.tool.invocation.started` / `soothe.tool.invocation.completed`
  - `interaction_mode` docs list the full mode set (agent / ask / plan / bypass)

### Removed
- Dead event constants with no host producer: `EventPlanBatchStarted` (host moved to `soothe.internal.plan.batch.started`, never broadcast), `EventMessageReceived`, `EventMessageSent`, `EventFinalReport`, `EventToolError`
- Dead inbound drop-priority branch for `soothe.ux.stream_tool_wire.tool_call_updates_batch` (live type is the bare `tool_call_updates_batch` envelope)
- Dissolved `soothe_sdk` mentions from package docs

### Changed
- Handshake `ClientVersion` reports `0.4.21`

## [0.4.20] - 2026-10-07

### Removed
- Drop autopilot system event constants from `events.go` and remove the autopilot-only `command_client.go` and its tests, aligning the Go client with the autopilot cleansing.

### Changed
- Handshake `ClientVersion` reports `0.4.20`

## [0.4.19] - 2026-09-27

### Fixed
- `DaemonSession.SendTurn` now threads `AutopilotRailID` through `SendTurnOptions` to `WithAutopilotRailID`, completing the v0.4.18 feature that was incompletely shipped at the appkit layer.

### Changed
- Handshake `ClientVersion` reports `0.4.19`

## [0.4.18] - 2026-09-13

### Added
- `autopilot_rail_id` support across all layers: `WithAutopilotRailID` functional option on `SendInput`, `InputOpts.AutopilotRailID` field on the `appkit.InputOpts` struct, and `autopilot_rail_id` param emission in both `SendInput` and `InputMessageForLoop` for loop-native autopilot rail selection.

### Changed
- Handshake `ClientVersion` reports `0.4.18`

## [0.4.17] - 2026-09-08

### Added
- `DaemonSession.SetClarificationMode(ctx, mode, interactionMode)` — hot-swap the clarification mode on a running goal (Python `DaemonSession.set_clarification_mode` parity). Sends `loop_set_clarification_mode` on the RPC sidecar with `mode` ("auto"/"manual") and an optional `interactionMode` ("bypass" swaps to the bypass graph; `""` omits the field to match the Python "omit when None" semantics). Returns `applied=true` when the swap lands on a live goal, `false` when no `loop_id` is bound or no goal is running.

### Changed
- Handshake `ClientVersion` reports `0.4.17`

## [0.4.16] - 2026-08-07

### Added
- `interaction_mode` parameter ("agent" / "ask") on `SendInput` (`WithInteractionMode`), `InvokeSkill`, `InputOpts`/`InputMessageForLoop`, and `DaemonSession.SendTurn`/`InvokeSkill` (Feature Set B)
- Blocking RPC helpers `LoopTree`, `LoopPrune`, `LoopDelete`, `LoopReattach` in `helpers.go` (Feature Set A gap)
- `TurnEventStats` expanded to full 12-field surface (total, messages, updates, custom, skipped, filtered_early, tool_calls, tool_results, text_chunks, heartbeats_dropped, post_idle_drained, inbound_dropped) matching the Python client (Feature Set C)
- `InboundDropped` delta attributed per turn in `iterTurnChunksLocked`
- `DaemonSession.InvokeSkill` method forwarding to the stream socket

### Changed
- `Client.InvokeSkill` signature gains `interactionMode string` parameter (positional callers updated)
- Handshake `ClientVersion` reports `0.4.16`

## [0.4.14] - 2026-08-07

### Changed
- Fix version bump for dependency sync
- Handshake `ClientVersion` reports `0.4.14`

## [0.4.13] - 2026-08-05

### Added
- `AutopilotTop` sends `include_terminal` (default `false`) for CLI `top` parity
- Handshake `ClientVersion` reports `0.4.13`

## [0.4.12] - 2026-07-31

### Changed
- Display card wire types renamed to `soothe.card.*` (`created` / `updated` / `finalized` / `replay.begin` / `replay.end`)

### Added
- `CardProjection` / `ParseCardCustomPayload` for applying live card frames
- `EventCardUpdated` / `EventCardFinalized`; card frames count as turn progress

## [0.4.8] - 2026-07-23

### Fixed
- `TurnRunner` settle-drains the pooled event channel before `SendMessage` (and again on turn exit)
- `TurnRunner` no longer arms a turn on leftover `status=running` alone; end markers before the first post-send content/progress frame are ignored, so early-complete leftovers cannot end the next turn with "no assistant content"

### Changed
- Handshake `ClientVersion` reports `0.4.8`

## [0.4.7] - 2026-07-23

### Fixed
- `TurnRunner` ignores stale pooled `status.idle` / `stopped` / turn-scoped `stream.end` until the current turn arms (post-send `running` or assistant content), preventing leftover end markers from ending the next turn early

### Changed
- Handshake `ClientVersion` reports `0.4.7`

## [0.4.6] - 2026-07-23

### Fixed
- `ConnectionPool.startReader` detaches from the Acquire/request context via `context.WithoutCancel`, so multi-turn reuse no longer inherits a cancelled `ReceiveMessages` stream
- `Acquire` rebuilds the slot when the event stream is dead even if the WebSocket still looks connected
- `InputMessageForLoop` emits a protocol-1 `loop_input` notification envelope (parity with `SendInput`); legacy top-level `{"type":"loop_input"}` was rejected by soothed ≥0.9
- `ResolveDeliverableFinalContent` falls back to accumulated streamed text when the deliverable event has empty content (StrangeLoop early-complete)

### Changed
- Handshake `ClientVersion` reports `0.4.6`

## [0.4.5] - 2026-07-19

### Added
- `Example_turnBoundary` and expanded `turn_boundary_test.go` (premature stream.end, stopped, empty content, phase early-complete)

### Changed
- Handshake `ClientVersion` reports `0.4.5`

## [0.4.4] - 2026-07-19

### Changed
- `TurnRunner` always ends turns via `TurnBoundary` (DaemonSession contract: gated `soothe.stream.end` / `status.idle` / `status.stopped`). `EventClassifier` is content + optional phase early-complete only — not the sole turn terminator
- Handshake `ClientVersion` reports `0.4.4`

### Added
- `TurnBoundary` + `IsDaemonTurnEndEvent` for pool-path turn end parity with `DaemonSession.IterTurnChunks`

## [0.4.3] - 2026-07-19

### Added
- `TreatStreamEndAsComplete` — soft-complete on turn-scoped `soothe.stream.end` with accumulated text (DaemonSession / soothe-cli parity)
- `GateTurnEndSignals` — when set with `TreatStatusIdleAsComplete`, ignore pre-running `status=idle` (continue-thread stub race)
- `TurnLifecycleGate` + `ClassifyTurn` — per-turn running/progress gates; `TurnRunner` allocates a gate when stream-end or gated idle is enabled
- `soothe.stream.end` recognized by `IsDeliverableCompletionEvent`

### Changed
- Handshake `ClientVersion` reports `0.4.3`

## [0.4.2] - 2026-07-19

### Removed
- Legacy loop phase `direct_model` from `DefaultDeliverablePhases` and `IsLoopAssistantPhase`
- Unphased `mode=messages` AI text no longer auto-completes a turn (accumulate only; finish via named phases / `status.idle`)
- Reject legacy `intent_hint` values `direct_llm`, `quiz`, and `direct_model`

### Changed
- Handshake `ClientVersion` reports `0.4.2`

## [0.4.1] - 2026-07-19

### Fixed
- `ReceiveMessages` now sends `delivery_ack` on terminal frames (parity with `ReadEvent`), preventing daemon 30s ack-drain stalls (Triarch IG-015)

### Added
- `chitchat` in `DefaultDeliverablePhases` and `IsLoopAssistantPhase` (SOCIAL fast-path)
- `AppKey` type + `ContextWithAppKey` / `AppKeyFromContext` — product conversation key, not a daemon id
- `ConnectionPool` ignores `pending-*` loop ids and preserves `SessionType` on create
- `QueryGate.SetSendCancel` / `ReplaceCancel` for HTTP pre-reserve + turn wiring
- `TurnRunner.ExecuteReserved` and `WithErrorData` for product SSE error payloads

### Changed
- Handshake `ClientVersion` reports `0.4.1`
- Pool/gate/turn/store APIs use `appKey` naming (was overloaded `sessionID`)
- `SessionEntry.AppKey` replaces `SessionEntry.SessionID`
- `BootstrapFunc` takes only daemon scope (`workspaceID`, `userID`); product `AppKey` via context
- `make verify` / CI require `golangci-lint` (errcheck Close handling in tests)


## [0.4.0] - 2026-07-18

### Changed
- Align subagent wire event constants with daemon names: `EventExplorer*` (`soothe.subagent.explorer.*`) and `EventDeepResearch*` (`soothe.subagent.deep_research.*`)
- Handshake `ClientVersion` reports `0.4.0`
- Examples use `preferred_subagent` values `explorer` / `deep_research`

### Removed
- Legacy `EventExplore*` / `EventTacitus*` constants and `soothe.subagent.explore.*` / `soothe.subagent.tacitus.*` namespaces

## [0.3.1] - 2026-07-17

### Added
- Full protocol-1 `autopilot_*` WebSocket RPCs on `Client` and `CommandClient` (status, submit, goals, wake/dream/resume, list/get jobs)

### Changed
- Handshake `ClientVersion` reports `0.3.1`
- README documents WebSocket-only autopilot control (no HTTP REST)

## [0.3.0] - 2026-07-17

### Added
- `appkit.DaemonSession` dual-socket turn streaming (`SendTurn`, `IterTurnChunks`, `EnsureConnected`)
- `CommandClient` for ephemeral jobs/cron one-shot RPCs
- Stream `delivery_ack` on terminal frames for daemon drain gating
- Priority-aware inbound backpressure with `InboundDropped` / `SetStreamDegradedCallback`
- Progressive examples `01`–`06` (hello → jobs)

### Changed
- Job blocking helpers use a single `RequestResponse` (no double-send)
- Connection pool enforces `MaxIdleTime` on acquire
- Handshake `ClientVersion` reports `0.3.0`
- README documents the four API entry-point tiers

### Fixed
- Job lifecycle example expectations aligned with single-RPC create

## [0.2.6] - 2026-07-15

See GitHub release notes for prior history.
