# Vision

OmniAudio is a **generic audio/DSP engine in Go** that any host can embed:
an audio graph with synthesis, sequencing, spatial audio, MIDI, voice, and
playback, plus the small signal/event-loop primitives it runs on.

## North star

Audio is infrastructure. Hosts — desktop apps, services, games, tools,
test harnesses — should be able to import this engine and get a working
signal chain without adopting anyone's UI toolkit, application shell, or
networking stack. The engine carries its own primitives (Signal, EventLoop)
so hosts plug into it rather than the reverse.

## Principles

1. **Generic by default.** A type that only serves one host belongs in that
   host, not here. The 2026-12-16 split from BQt exists to enforce this.
2. **No UI in core.** Surfaces are the host's job. This is why the split
   extracted `signal/` out of `internal/ui` rather than importing a toolkit.
3. **Honest claims.** Build, vet, test, and race results are measured and
   recorded — never assumed from a green badge or a passing glance.
   Documentation states what is verified and what is not.
4. **Small surface, deep behavior.** Prefer a compact exported API with real
   internals over a wide, shallow one. Exported names are a promise.

## What this is not

- Not a DAW, not a plugin host, not a UI framework.
- Not a replacement for BQt — BQt keeps its copy; this repo is where the
  audio idea lives and evolves generically.
