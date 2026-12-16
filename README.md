# OmniAudio

Generic audio/DSP engine in Go: an audio graph with synthesis,
sequencing, spatial audio, MIDI, voice, and playback — plus the small
signal/event-loop primitives it runs on. Standalone and
minimal-assumption: no UI toolkit, no application, no single consumer.

## Origin

Split out of BQt (`robertpelloni/bqt`, `internal/audio`) on 2026-12-16
under Robert's split-by-idea direction: the toolkit collections were
separated by idea into generic, reusable projects. The source remains
in BQt as well; this repo is where the audio idea lives from here.
Source state at split: BQt main @ `5c6e0cca` (v1.2.64+, post-revival).
This was the most substantial original code in any of the three
toolkit repos — and it was never UI. It just lived in one.

## Genericity changes made at split

- The audio code depended on BQt's `internal/ui` only for two tiny
  primitives: `Signal`/`NewSignal` (signals.go, ~1.2 KB) and the queued
  `EventLoop`/`GetEventLoop` (event_loop.go, ~1.7 KB). Those two files
  were extracted into the local `signal/` package (package renamed,
  BQt branding removed from logs/comments) — a generic engine carries
  its own primitives instead of importing a UI toolkit.
  All `ui.` references in the audio code now read `signal.`.
- The mesh-coupled adapters (`cluster.go`, `mesh_bridge.go`,
  `midi_mesh.go`) now import the standalone
  [OmniMesh](https://github.com/robertpelloni/omnimesh) module instead
  of BQt's `internal/net`. Same code, honest dependency.
- Everything else is byte-identical to the BQt source at the split
  commit, tests included.

## Contents

- Audio graph: `audio_graph.go`, `omni_gain.go`, `dsp_filters.go`,
  `dsp_math.go`
- Synthesis & sequencing: `synthesizer.go`, `sequencer.go`,
  `master_clock.go`, `voice_engine.go`
- Spatial & playback: `spatial_audio.go`, `audio_player.go`
- MIDI: `midi_handler.go`, `midi_mesh.go`, `juce_primitives.go`
  (JUCE-modelled DSP primitives, as named in the source)
- Mesh adapters: `cluster.go`, `mesh_bridge.go`
- `signal/` — Signal + queued EventLoop primitives

## Status

Alpha. Extracted 2026-12-16; local build/vet/test results are
reported in the split record, not assumed.
