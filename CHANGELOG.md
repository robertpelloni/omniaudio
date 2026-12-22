# Changelog

All notable changes to OmniAudio. Versions are owned by `VERSION.md`.

## 0.1.0-alpha — 2026-12-19

### Added

- **2026-12-16 — split import.** Audio/DSP engine extracted from BQt
  (`robertpelloni/bqt`, `internal/audio`) @ `5c6e0cca` under Robert's
  split-by-idea direction: audio graph, synthesis, sequencing, spatial audio,
  MIDI, voice, playback, DSP math/filters, master clock, player.
- **`signal/` package.** `Signal` + queued `EventLoop` primitives extracted
  from BQt `internal/ui` so the engine carries its own primitives instead of
  importing a UI toolkit.
- **Mesh adapters** (`cluster.go`, `mesh_bridge.go`, `midi_mesh.go`) import
  standalone OmniMesh instead of BQt `internal/net`.
- **2026-12-18/19 — governance docs.** `README.md`, `BUILDER-PROMPT.md`,
  `prompts.txt`, `report.md`, `VERSION.md`, `CHANGELOG.md`, `TODO.md`,
  `ROADMAP.md`. Builder-prompt lineage v1 → v2 → v3 recorded in `report.md`.

### Fixed

- **2026-12-19 — data race in `midi_handler_test.go`** (found by
  `go test -race`): the `CurrentDeviceChanged` callback wrote `emittedDevice`
  *after* `wg.Done()`, so `wg.Wait()` did not synchronize the test's read.
  Capture now happens inside `once.Do` before `Done`.
- **2026-12-19 — singleton state leak broke `go test -count=N` (N>1).**
  `AudioPlayer.SetSource`, `MasterClock.SetBpm`, and `MidiHandler.SetCurrentDevice`
  correctly emit only on change, but the integration tests never reset the
  singleton's state, so runs 2+ timed out waiting for signals that never
  fired. Tests now reset `source` / `BPM` / `currentDevice` at start.
- **2026-12-19 gap-extraction pass 2: `BiquadFilter` was not a biquad.**
  `ProcessBlock` fed *inputs* back instead of outputs, had no `b0` term, and
  used `b1` for both the direct and delayed path (an FIR masquerading as a
  biquad). `SetType` / `SetCutoff` / `SetResonance` never recomputed
  coefficients (silent DSP no-ops), `SetLowPass` used a non-RBJ `b1`, and
  `NewBiquadFilter` shipped `a0=0` so the first `Process` divided by zero.
  Now an RBJ-cookbook biquad in Direct Form I with normalized coefficients,
  a seeded constructor, and recomputation from every setter. Regression tests
  pin type/cutoff/resonance recomputation, DC blocking, high-frequency
  attenuation, and state continuity across split `ProcessBlock` calls.
- **2026-12-19 gap-extraction pass 2: false claims in `spatial_audio.go`
  and `cluster.go`.** `PlaySpatialClick` / `PlaySpatialNotification` logged
  "Playing" while only computing pan and emitting a signal; `DistributeDSPTask`
  logged "offloaded to Mesh Cluster" while `Broadcast` silently drops the
  payload at zero peers. Logs now state signal-only intent and report the
  actual peer count.
- **2026-12-19 gap-extraction pass 3: `Synthesizer` voice map was keyed on
  note alone.** The `channel` argument to `NoteOn`/`NoteOff` was accepted and
  ignored, so the same note on two channels collapsed into one voice and
  either channel's `NoteOff` killed it. Voices are now keyed on
  `(channel, note)`. `Process` also summed voices in Go map-range order
  (randomized), making float32 output nondeterministic run to run; it now
  snapshots voices in deterministic `(channel, note)` order. Regression
  tests cover cross-channel isolation and render determinism. Stale
  "BQt Event Loop" comments in `synthesizer.go` / `omni_gain.go` renamed to
  the OmniAudio EventLoop.
- **2026-12-19 gap-extraction pass 4: `Synthesizer` voice stealing and
  MIDI velocity-0.** `NoteOn` silently dropped notes at the polyphony limit
  ("no voice stealing implemented yet"). It now steals the oldest voice
  (lowest birth seq, deterministic) and logs the victim instead of
  discarding the new note. Also: `NoteOn` with velocity 0 is now a NoteOff
  per MIDI convention (previously it started a zero-velocity voice), and
  polyphony 0 now accepts no voices (previously the steal-from-empty path
  would have inserted one). Regression tests cover steal-oldest,
  retrigger-does-not-steal, velocity-0-as-NoteOff, and zero polyphony.
- **2026-12-19 gap-extraction pass 5: removed dead duplicate filter.**
  `dsp_math.FilterNode` (TPT state-variable, "OmniFilter-Go") had no
  caller outside its own test, and its name read like a variant of
  `dsp_filters.BiquadFilter` ("OmniFilter"), the RBJ biquad the JUCE bridge
  actually maps. Both files deleted. The TPT topology is genuinely
  different DSP (topology-preserving transform, cheap coefficient update,
  safe under modulation) and is parked in `IDEAS.md` to return as
  `OmniTPTFilter` if a consumer needs it.
- **2026-12-19 gap-extraction pass 6: `spatial_audio.go` dead `y` and
  `screenHeight`.** `CalculatePan(x, y)` accepted `y` but never read it —
  stereo pan is purely horizontal — and `screenHeight` was stored by
  `SetScreenDimensions` but never read anywhere. Removed the dead parameter
  and field: `CalculatePan(x float64)`, `SetScreenWidth(width float64)`,
  and the `PlaySpatialClick` / `PlaySpatialNotification` APIs drop `y`.
  Screen coordinates are now honest about what the engine actually uses.
- **2026-12-20 gap-extraction pass 7: `signal/event_loop.go` restart race.**
  `Stop()` was non-blocking, so `Stop()` + `Run()` could leave the previous
  loop goroutine mid-batch while the new one started draining the same
  queue — two goroutines executing tasks concurrently, breaking the
  serialized-execution contract. `Stop()` now waits for `Run()` to fully
  exit (via a `done` channel) before returning. Regression test
  `TestEventLoopStopWaitsForRunExit` pins the contract.
  `TestSignalEmission` also relied on a prior test's leftover running loop;
  it now starts its own.
- **2026-12-20 gap-extraction pass 8: API surface cleanup.** Exported names
  reviewed for accidental surface area. `Voice` unexported (was exported but
  purely internal to `Synthesizer`); `DSPTask` deleted (exported struct with
  zero call sites). Remaining JUCE naming in `juce_primitives.go` is a
  deliberate alias-story pivot, parked in `IDEAS.md`.
- **2026-12-20 gap-extraction pass 9: `Signal.Disconnect`.** `Signal` had no
  detach path — `Connect` appended listeners permanently, so any
  auto-subscription (e.g. sequencer-to-clock) would couple components to
  the process-wide EventLoop forever. `Connect` now returns a listener ID;
  `Disconnect(id)` removes that listener for future emits. Backward-
  compatible: existing `Connect` call sites can ignore the return value.
  Regression test `TestSignalDisconnect` pins the contract.
- **2026-12-20 gap-extraction pass 10: gofmt + line-ending normalization.**
  `gofmt -l` flagged 31 of 34 Go files: `core.autocrlf=true` checked out
  CRLF, which gofmt rejects. `.gitattributes` now pins `*.go text eol=lf`
  (matching Go tooling conventions). `gofmt -w` applied real formatting
  fixes (import ordering, struct field alignment, single-line `if`
  expansion) in 12 files; the remaining 19 were pure line-ending.
  `gofmt -l` is now clean. CI now enforces it (`test -z "$(gofmt -l .)"`).
- **2026-12-20 gap-extraction pass 11: test-coverage gaps closed.** Coverage
  profile showed five public methods at 0%: `Sequencer.TickBeat` (the only
  public sequencing method), `MasterClock.Reset`, `MeshAudioNode.Name` /
  `Process`, `SyncVoiceToGraph`, and `JUCEProxyNode.Process`, plus the
  `CalculatePan` invalid-width branch. Regression tests added for each;
  root-package coverage 90.0% -> 92.1%.
- **2026-12-20 gap-extraction pass 12: `AudioGraph` branch coverage.** Mid-range
  coverage (50-90%) hid untested error/edge branches: `AudioGraph.Connect`
  at 63.6% had two untested error returns (missing src/dest node), and
  `processOrder` at 75.0% had untested cycle-fallback and stale-link skip
  branches. `newTestGraph()` helper constructs a fresh `AudioGraph` (no
  singleton reset hazard). Tests cover `Connect` error paths, `processOrder`
  cycle fallback, orphan nodes, and stale links. `Connect` 63.6% -> 100%,
  `processOrder` 75.0% -> 97.7%; root-package coverage 92.1% -> 95.1%.

### Added

- **2026-12-19 — CI.** `.github/workflows/ci.yml`: build, vet, and
  `go test -race -count=2 ./...` on push to `main` and on PRs.
- **2026-12-19 — governance docs.** `VISION.md`, `DEPLOY.md` (library, not a
  service — stated honestly), `IDEAS.md` (parked pivots, including per-host
  EventLoop injection).

### Fixed (gap-extraction pass 1)

- **2026-12-19 `AudioGraph.Connect` was dead at process time.**
  `ProcessBlock` iterated the node map in nondeterministic order and never
  read `links`. It now runs nodes in a deterministic topological order
  derived from `Connect` edges (Kahn's algorithm, name-tied, cycle fallback),
  so links actually determine processing sequence.
- **2026-12-19 I/O-boundary log lines claimed native hardware I/O that does
  not exist** (`audio_player.go`, `midi_handler.go`, `voice_engine.go`,
  `mesh_bridge.go`, `midi_mesh.go`). Rewritten to state what the code actually
  does (state machine, virtual device, buffer only).

### Verified

- `go build ./...`, `go vet ./...`, `go test ./...` green on Go 1.27.5
  (verified 2026-12-19, both `omniaudio` and `omniaudio/signal`).
- `go test -race -count=3 ./...` green after the fixes above
  (verified 2026-12-19).
