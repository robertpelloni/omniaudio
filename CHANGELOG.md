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

### Verified

- `go build ./...`, `go vet ./...`, `go test ./...` green on Go 1.27.5
  (verified 2026-12-19, both `omniaudio` and `omniaudio/signal`).
