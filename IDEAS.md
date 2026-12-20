# Ideas

Aggressive, creative, or structural pivots worth keeping — parked so they
don't rot in chat logs. None of these are committed work. Each entry needs
a champion and a consumer before it moves to `ROADMAP.md` / `TODO.md`.

## Engine depth

- **Real-time guarantees as testable claims.** Document what "real-time"
  means for this engine (buffer sizes, callback budget, lock scope) and
  back it with a benchmark suite that fails on regression, not just a
  sentence in the README.
- **Host audio adapters at the edge.** WASAPI / CoreAudio / ALSA as thin
  adapter packages (`audio/wasapi`, …) that push buffers into the engine,
  never assumptions baked into core. Core stays pure Go + `signal/`.
- **Deterministic offline render.** A `Render(transport) []float32` path
  that walks the graph without a device, for tests and batch export. The
  graph already looks close; the missing piece is a transport clock that
  is not wall-clock.

## Graph & DSP

- **TPT state-variable filter as a second topology.** A Zavalishin TPT SVF
  (the deleted `FilterNode`, last seen at `111a43e` in `dsp_math.go`) is a
  genuinely different filter from the RBJ biquad in `dsp_filters.go`:
  topology-preserving transform, cheap coefficient update (`g = tan(w/2)`,
  no full RBJ recompute), and it stays well-behaved under aggressive
  modulation. Worth adding back as a named node (`OmniTPTFilter`, clearly
  distinct from `OmniFilter`) if a consumer needs modulated cutoff. It was
  removed 2026-12-19 only because nothing called it and its name read like a
  variant of the same filter. Bring it back with real attenuation tests and
  a mutex, not the weak "buffer changed" assertion it had.
- **Node presets / graph serialization.** Save/load a graph as JSON so hosts
  can ship patch libraries. Needs a versioned schema from day one.
- **SIMD / assembly paths for the hot loops** in `dsp_filters.go` behind
  `//go:build` tags, scalar fallback always present.
  Measure first; only optimize what a benchmark shows is hot.

## Signal / event loop

- **Per-host EventLoop injection.** `Emit` currently uses the global loop.
  Letting a host supply its own loop (or a direct/caller-run mode) would
  unlock embedding in hosts that already have an event loop — and would make
  test isolation trivial. This is the structural fix hinted at by the
  singleton state leaks we patched in tests on 2026-12-19.
- **Priority / coalescing for queued slots.** GraphChanged currently emits
  once per mutation; a coalescing queue would cut churn in bulk-edit hosts.

## Mesh

- **Backpressure and failure policy for mesh DSP offload** (`cluster.go`,
  `mesh_bridge.go`). Today offload is fire-and-forget in spirit; a real host
  needs a story for peer loss mid-buffer.

## Naming

- **`juce_primitives.go` alias story.** The file name is provenance, not
  branding. If the exported names leak "JUCE" into a generic engine's API,
  add generic aliases and deprecate the originals before v1.0.
