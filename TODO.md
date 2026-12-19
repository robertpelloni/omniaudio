# OmniAudio — TODO

Immediate tasks and bug fixes. Long-horizon milestones live in `ROADMAP.md`.

## Tier 1 — Core / High-Urgency

- [ ] **Gap-extraction audit (first real pass).** Walk each surface
  (`audio_graph`, `synthesizer`, `sequencer`, `spatial_audio`, `midi_handler`,
  `voice_engine`, `audio_player`, `dsp_*`, `master_clock`, mesh adapters,
  `signal/`) against the README's genericity claim: unfinished logic, fragile
  paths, over-engineered abstractions, BQt-shaped assumptions that should be
  generic. A grep for `TODO|FIXME|XXX|HACK|panic|not implemented` over the
  2026-12-19 tree found **zero markers** — the audit is behavioral, not
  marker-driven. Record findings here as they land.
- [ ] **First external consumer.** The README promises "no single consumer";
  nothing outside this repo has imported it yet. A real consumer (BQt
  re-import, a host app, or a test harness) is the honest test of the
  genericity claim.

## Tier 2 — Active Supporting

- [x] **Core docs parity** — `VERSION.md`, `CHANGELOG.md`, `TODO.md`,
  `ROADMAP.md` written 2026-12-19 (builder-prompt documentation governance).
  `README.md` remains the human-facing overview. Still open below the line:
- [ ] **CI.** No workflow file runs `go build` / `go vet` / `go test` on
  push. Add a minimal GitHub Actions (or equivalent) job so the green local
  result is not the only gate.
- [ ] **`DEPLOY.md` / `IDEAS.md` / `VISION.md`.** Governance wants these too.
  `DEPLOY.md` is mostly N/A for a library (note that honestly in the file
  rather than skipping it); `VISION.md` should state the engine's north star
  beyond the README; `IDEAS.md` catches aggressive pivots so they don't rot
  in chat logs.

## Tier 3 — Long-Horizon

- [ ] **API freeze review.** Before v1.0, review exported names in the root
  package and `signal/` for accidental surface area. `juce_primitives.go`
  naming (JUCE-modelled DSP) may want a generic alias story.
- [ ] **Race-detector soak.** `concurrent_audio_graph_test.go` exists; run
  `go test -race ./...` on a schedule (or in CI) so the concurrency claims
  stay true.
- [ ] **Version tags.** Cut `v0.1.0` from `VERSION.md` once the first
  consumer lands.

## Done (carried forward)

- [x] **Split import** from BQt `internal/audio` + `signal/` extraction
  (2026-12-16). Build/vet/test green.
- [x] **Mesh adapters** point at standalone OmniMesh, not `internal/net`.
- [x] **Builder-prompt lineage** v1 → v2 → v3 recorded in `report.md`;
  `prompt-cycle.txt` / `prompts.txt` byte-exact at the v3 pin
  (`33c2adec…f2340`).
