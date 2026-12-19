# OmniAudio — ROADMAP

Long-term milestones. Immediate work lives in `TODO.md`.

## Vision

A generic, standalone audio/DSP engine in Go: graph, synthesis, sequencing,
spatial audio, MIDI, voice, and playback — reusable by any host, with no UI
toolkit, no application shell, and no single consumer baked in. It carries
its own signal/event-loop primitives so hosts plug into it rather than the
reverse.

## Milestones

### M0 — Split baseline (DONE, 2026-12-16)
Audio engine + `signal/` extracted from BQt (`internal/audio`, `internal/ui`)
@ `5c6e0cca`. Mesh adapters retargeted to standalone OmniMesh. Tests imported
and green. This repo exists.

### M1 — Governance & honest surface (NEXT)
Docs parity (`VERSION.md` / `CHANGELOG.md` / `TODO.md` / `ROADMAP.md` landed
2026-12-19; `VISION.md` / `DEPLOY.md` / `IDEAS.md` still open), CI gate on
build/vet/test, and the first behavioral gap-extraction pass. Goal: the
repo's claims match its code.

### M2 — First real consumer
Someone other than this repo imports the module. That consumer drives the
API cleanup (exported surface review, naming, ergonomics) that speculation
cannot. BQt re-import as a thin consumer is a natural candidate.

### M3 — v1.0 API freeze
Stable exported surface, race-detector soak in CI, version tags cut from
`VERSION.md`, and a short compatibility promise in `README.md`.

### M4 — Depth (long horizon)
Where the engine goes once it's honestly generic and actually used: richer
DSP, real-time guarantees documented and tested, optional host adapters
(ALSA/CoreAudio/WASAPI — but only as adapters, never as the core's
assumption), and a benchmark suite that catches regressions the way the
test suite catches breakage.

## Non-goals

- **No UI toolkit in core.** That was the point of the split. Hosts own
  their surfaces; the engine owns audio.
- **No single-consumer coupling.** If a type only exists for one host, it
  belongs in that host.
