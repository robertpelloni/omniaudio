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
  - **[NOTED]** `Signal.Emit` posts to the **global** EventLoop; tests share
    one loop via `GetEventLoop()`. Structural fix (per-host loop injection)
    parked in `IDEAS.md`. Not blocking: tests pass with the state resets.
  - Remaining surfaces (`audio_graph`, `sequencer`, `spatial_audio`,
    `voice_engine`, `dsp_*`, mesh adapters) **not yet walked** behaviorally.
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

- [ ] **API freeze review.** Before v1.0, review exported names in the root
  package and `signal/` for accidental surface area. `juce_primitives.go`
  naming (JUCE-modelled DSP) may want a generic alias story — see `IDEAS.md`.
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
