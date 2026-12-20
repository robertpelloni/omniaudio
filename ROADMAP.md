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

### M1 — Governance & honest surface (DONE, 2026-12-19)
Docs parity (`VERSION.md` / `CHANGELOG.md` / `TODO.md` / `ROADMAP.md` /
`VISION.md` / `DEPLOY.md` / `IDEAS.md` landed 2026-12-19), CI gate on
build/vet/test (`.github/workflows/ci.yml`), and three behavioral
gap-extraction passes over all 13 engine surfaces (`audio_graph`,
`voice_engine`, `midi_handler`, `audio_player`, `mesh_bridge`, `midi_mesh`,
`sequencer`, `spatial_audio`, `dsp_math`, `dsp_filters`, `cluster.go`,
`master_clock`, `synthesizer`). The repo's claims now match its code:
I/O boundaries are labeled as state machines, `Connect` drives real
processing order, the biquad is a real RBJ biquad, and synthesizer voices
are keyed per channel. Remaining gaps are recorded in `TODO.md`.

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

Known architectural gaps carried from the 2026-12-19 gap extraction
(details in `TODO.md`):

- **Per-link buffer routing / fan-in mixing.** `AudioGraph.Connect` defines
  processing *order* only; every node sees the same shared buffer in
  sequence. True per-edge buffers is a real architecture change.
- **Transport-driven sequencing.** `Sequencer.TickBeat()` has no engine
  caller and `MasterClock.TickChan` is write-only. Wiring them needs a
  disconnectable signal or a transport owner (`Signal.Connect` currently
  has no `Disconnect`, so auto-subscription would couple every Sequencer to
  the process-wide clock permanently).
- **Voice stealing.** `Synthesizer.NoteOn` drops notes at the polyphony
  limit. Oldest/lowest-velocity stealing is real missing DSP behavior.
- **Filter topology dedup.** `dsp_math.FilterNode` (TPT) and
  `dsp_filters.BiquadFilter` (RBJ) both exist; only the biquad is mapped by
  the JUCE bridge. Pick one or keep both as named topologies.

## Non-goals

- **No UI toolkit in core.** That was the point of the split. Hosts own
  their surfaces; the engine owns audio.
- **No single-consumer coupling.** If a type only exists for one host, it
  belongs in that host.
