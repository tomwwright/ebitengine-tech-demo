# Ebiten Tech Demo

A small top-down 2D RPG-style tech demo built with [Ebitengine](https://ebitengine.org/) in Go. It runs on desktop and in the browser (WebAssembly), with keyboard and touch controls.

Features: Tiled tilemap rendering with animated tiles, an animated player character, camera follow, layered occlusion, tile-shape collisions, typewriter dialogue, scripted interactions and triggers (YAML), persistent game state, teleports, music/audio, screen filters and camera zoom.

## Controls

| Input | Action |
| --- | --- |
| Arrow keys | Move |
| Space | Interact / advance dialogue |
| Touch / mouse stroke | Move (swipe) / tap to interact |

## Requirements

- Go 1.22.4+ (see `go.mod`)
- Linux desktop builds (not needed when using `GOOS=windows`, e.g. from WSL) need the usual Ebitengine system packages (e.g. `libx11-dev libxrandr-dev libxcursor-dev libxinerama-dev libxi-dev libgl1-mesa-dev libasound2-dev`). See the [Ebitengine install guide](https://ebitengine.org/en/documents/install.html).

## Commands

```sh
# Run (desktop)
go run .

# Test
go test ./...
# On WSL/Linux without the X11 dev libraries, cross-target Windows (no cgo needed):
GOOS=windows go test ./...

# Build desktop binary
go build -o ebiten-tech-demo .

# Build for web (WebAssembly)
cp "$(go env GOROOT)/misc/wasm/wasm_exec.js" web/
GOOS=js GOARCH=wasm go build -o web/game.wasm *.go
gzip -f web/game.wasm

# Serve the web build locally (any static server), then open http://localhost:8080
python3 -m http.server 8080 --directory web
```

Notes:

- `web/index.html` fetches and decompresses `game.wasm.gz`, so the gzip step is required. `*.wasm`, `*.wasm.gz` and `wasm_exec.js` are git-ignored.
- On Go 1.24+, `wasm_exec.js` lives at `$(go env GOROOT)/lib/wasm/wasm_exec.js`.
- Tilesets, tilemaps, interaction YAML and audio are embedded into the binary via `go:embed`, so no runtime asset files are needed.

## Publishing

The web build is published with [AWS Amplify](https://docs.aws.amazon.com/amplify/latest/userguide/build-settings.html). `amplify.yml` installs Go 1.22.4 (via asdf), builds the WASM binary, gzips it, and serves the `web/` directory as the site artifact. Pushing to the connected branch triggers a build and deploy; there is no manual publish step.

## Documentation

See [DEVELOPING.md](DEVELOPING.md) for the code architecture and how to add content.
