# OmniAudio — TODO

Immediate tasks and bug fixes. Long-horizon milestones live in `ROADMAP.md`.

## Tier 1 — Core / High-Urgency

- [ ] **Gap-extraction audit (first real pass, started 2026-12-19).** Walk
  each surface (`audio_graph`, `synthesizer`, `sequencer`, `spatial_audio`,
  `midi_handler`, `voice_engine`, `audio_player`, `dsp_*`, `master_clock`,
  mesh adapters, `signal/`) against the README's genericity claim: unfinished
  logic, fragile paths, over-engineered abstractions, BQt-shaped assumptions
  that should be generic. A grep for `TODO|FIXME|XXX|HACK|panic|not
  implemented` over the 2026-12-19 tree found **zero markers** — the audit is
  behavioral, not marker-driven. **First pass findings (verified under
  `go test -race -count=3`):**
  - **[FIXED]** Data race in `midi_handler_test.go`: `emittedDevice` was
    written after `wg.Done()`, so `wg.Wait()` did not synchronize the read.
    Caught by `go test -race`. Fix: capture inside `once.Do` before `Done`.
  - **[FIXED]** Singleton state leak broke `go test -count=N` (N>1):
    `AudioPlayer.SetSource`, `MasterClock.SetBpm`, `MidiHandler.SetCurrentDevice`
    only emit on change (correct), but tests never reset the singleton's
    state, so run 2+ timed out waiting for signals that never fire. Fix:
    reset `source`/`BPM`/`currentDevice` at test start alongside the signal
    reset. Verified green under `-race -count=3`.
  - **[FIXED]** `audio_graph.Connect` was dead at process time:
    `ProcessBlock` iterated the node map in nondeterministic order and never
    read `links`. Fixed 2026-12-19: `ProcessBlock` now runs nodes in a
    deterministic topological order derived from `Connect` edges (Kahn's
    algorithm, name-tied, cycle fallback). Buffer routing between nodes is
    still shared-buffer sequential, not per-link; recorded as a real gap below.
  - **[FIXED]** I/O-boundary log lines claimed native hardware I/O that does
    not exist (`audio_player.go`, `midi_handler.go`, `voice_engine.go`,
    `mesh_bridge.go`, `midi_mesh.go`). Rewritten to state what the code
    actually does (state machine, virtual device, buffer only).
  - **[FIXED]** `BiquadFilter` was not a biquad (pass 2, 2026-12-19):
    `ProcessBlock` fed inputs back instead of outputs and had no `b0`
    (FIR in disguise); `SetType`/`SetCutoff`/`SetResonance` never recomputed
    coefficients; `NewBiquadFilter` shipped `a0=0` (div-by-zero on first
    `Process`). Now RBJ-cookbook Direct Form I with a seeded constructor and
    recomputation from every setter. Regression tests added
    (`dsp_filters_test.go`).
  - **[FIXED]** False claims in `spatial_audio.go` ("Playing Click/
    Notification" while signal-only) and `cluster.go` ("offloaded to Mesh
    Cluster" while `Broadcast` drops at zero peers). Logs now state intent
    and report real peer count.
  - **[FIXED]** `Synthesizer` voice map keyed on note alone (pass 3,
    2026-12-19): `channel` was accepted and ignored, so the same note on two
    channels collapsed into one voice and either `NoteOff` killed it. Now
    keyed on `(channel, note)`. `Process` also summed in map-range order
    (randomized) making float32 output nondeterministic; now snapshots
    voices in deterministic `(channel, note)` order.
  - **[FIXED]** `Synthesizer` had no voice stealing (pass 4, 2026-12-19):
    `NoteOn` silently dropped notes at the polyphony limit. It now steals
    the oldest voice (lowest birth seq, deterministic) and logs the victim.
    Also fixed: velocity-0 `NoteOn` is a NoteOff per MIDI convention
    (previously started a zero-velocity voice); polyphony 0 accepts no
    voices (previously the steal-from-empty path would have inserted one).
  - **[FIXED]** Duplicate filter implementations (pass 5, 2026-12-19):
    `dsp_math.FilterNode` (TPT SVF, "OmniFilter-Go") had no caller outside
    its own test and its name read like a variant of `BiquadFilter`
    ("OmniFilter"), the RBJ biquad the JUCE bridge actually maps. Deleted
    `dsp_math.go` / `dsp_math_test.go`; the TPT topology is real DSP value
    and is parked in `IDEAS.md` (bring back as `OmniTPTFilter` if a consumer
    needs modulated cutoff).
  - **[FIXED]** `spatial_audio.go` dead `y` parameter and `screenHeight`
    field (pass 6, 2026-12-19): `CalculatePan(x, y)` ignored `y` (pan is
    purely horizontal) and `screenHeight` was set but never read. Removed
    both: `CalculatePan(x float64)`, `SetScreenWidth(width float64)`, and
    the Play APIs drop `y`. Screen coordinates are now honest about what
    the engine actually uses.
  - **[FIXED]** `signal/event_loop.go` restart race (pass 7, 2026-12-20):
    `Stop()` was non-blocking, so a `Stop()` + `Run()` restart could leave
    the old loop goroutine mid-batch while the new one started draining the
    same queue — two goroutines running tasks concurrently, breaking the
    serialized-execution contract. `Stop()` now waits (via a `done` channel)
    for `Run()` to fully exit before returning. `TestEventLoopStopWaitsForRunExit`
    pins the contract. `TestSignalEmission` was also relying on a previous
    test's leftover running loop; it now starts its own.
  - **[NOTED]** `Signal.Emit` posts to the **global** EventLoop; tests share
    one loop via `GetEventLoop()`. Structural fix (per-host loop injection)
    parked in `IDEAS.md`. Not blocking: tests pass with the state resets.
  - **All surfaces walked behaviorally** as of 2026-12-20 pass 7
    (`dsp_math.go` since deleted in pass 5):
    `audio_graph`, `voice_engine`, `midi_handler`, `audio_player`,
    `mesh_bridge`, `midi_mesh`, `sequencer`, `spatial_audio`,
    `dsp_filters`, `cluster.go`, `master_clock`, `synthesizer`,
    `signal/event_loop`.
  - **Gap: per-link buffer routing.** `Connect` defines processing *order*
    only; every node sees the same shared buffer in sequence. True
    per-edge buffers / fan-in mixing is a real architectural gap, not a
    wording issue. Long-horizon: `ROADMAP.md`.
  - **Gap: sequencer never ticks.** `Sequencer.TickBeat()` has no caller in
    the engine; `MasterClock.TickChan` is write-only (written, never read).
    `TickBeat` is documented as a manual driver. Auto-wiring
    `MasterClock.Beat -> TickBeat` is deliberately not done: without a
    detach path, an auto-subscription would couple every `Sequencer` to the
    process-wide clock permanently. `Signal.Disconnect` (pass 9) now provides
    that detach path; the remaining decision is whether to auto-wire with
    explicit teardown or introduce a transport owner. Long-horizon:
    `ROADMAP.md`.
- [ ] **First external consumer.** The README promises "no single consumer";
  nothing outside this repo has imported it yet. A real consumer (BQt
  re-import, a host app, or a test harness) is the honest test of the
  genericity claim.

## Tier 2 — Active Supporting

- [x] **Core docs parity** — `VERSION.md`, `CHANGELOG.md`, `TODO.md`,
  `ROADMAP.md` written 2026-12-19. `README.md` remains the human-facing
  overview.
- [x] **CI** — `.github/workflows/ci.yml` (2026-12-19): build, vet,
  `go test -race -count=2 ./...` on push to `main` and on PRs.
- [x] **`VISION.md` / `DEPLOY.md` / `IDEAS.md`** written 2026-12-19.
  `DEPLOY.md` is honest that this is a library, not a service.

## Tier 3 — Long-Horizon

- [x] **API freeze review** (pass 8, 2026-12-20). Exported names in the root
  package and `signal/` reviewed for accidental surface area. Fixed:
  `Voice` unexported (was exported but purely internal to `synthesizer.go`);
  `DSPTask` deleted (exported, zero call sites). Remaining JUCE naming
  (`juce_primitives.go`) is a deliberate alias-story pivot — see `IDEAS.md`.
- [x] **Race-detector soak.** `go test -race ./...` run 2026-12-19 (found and
  fixed one race; `-race -count=3` green after fixes). Wired into CI so it
  runs on every push.
- [ ] **Version tags.** Cut `v0.1.0` from `VERSION.md` once the first
  consumer lands.

## Done (carried forward)

- [x] **Split import** from BQt `internal/audio` + `signal/` extraction
  (2026-12-16). Build/vet/test green.
- [x] **Mesh adapters** point at standalone OmniMesh, not `internal/net`.
- [x] **Builder-prompt lineage** v1 → v2 → v3 recorded in `report.md`;
  `prompt-cycle.txt` / `prompts.txt` byte-exact at the v3 pin
  (`33c2adec…f2340`).
