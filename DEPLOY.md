# Deploy

**OmniAudio is a Go library, not a service.** There is nothing to deploy in
the server sense: no daemon, no endpoint, no runtime to keep alive. That is
deliberate — see `VISION.md`.

## What "release" means here

1. **Consumable module.** A host runs `go get github.com/robertpelloni/omniaudio`
   (or a version tag) and imports it. The module path is the deployment unit.
2. **Version tags.** Releases are git tags cut from the version line in
   `VERSION.md` (`v0.1.0`, `v0.2.0`, …). Tags are cut only when the exported
   surface is in a state we are willing to stand behind — see the API freeze
   item in `TODO.md`.
3. **CI is the gate.** `.github/workflows/ci.yml` runs build, vet, and
   `go test -race -count=2 ./...` on every push to `main` and on PRs. A red
   CI is a release blocker.

## Host-side deployment notes

- **No global install step.** Hosts vendor or module-manage this library.
- **No config file.** The engine takes parameters in code (graph nodes,
  synth settings, device names). Hosts own their configuration story.
- **Race detector in CI is part of the contract.** If you ship a host that
  drives the engine from multiple goroutines, run your own `-race` soak
  against the version you pin.

## What we do not do

- No container images, no systemd units, no cloud deploy pipeline. If this
  engine ever grows a reference server or a CLI tool, that tool gets its
  own deploy story — it does not turn the library into a service.
- No compiled release binaries are published from this repo (and per policy
  they are never deleted during builds, because we do not produce them).
