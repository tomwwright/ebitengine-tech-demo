# Developing

A guide to how the code is organised. For build/test commands see [README.md](README.md).

## Big picture

The game is an **ECS** (entity-component-system) built on [donburi](https://github.com/yohamta/donburi) on top of Ebitengine. Content (map, collisions, objects, dialogue scripts) is authored externally in **Tiled** (`.tmx`) plus a **YAML** interactions file, and converted into entities at start-up.

```
main.go                      Ebiten Game; embeds tilesets/ + assets/
  └─ tiled.Load              reads .tmx + tileset images + interactions YAML
      └─ tilemap.BuildFromTiled   Tiled → engine-neutral TileMap
          └─ scenes.LoadScene     TileMap → entities in the ECS world
              └─ TilemapScene.Update/Draw   runs systems each frame
```

## Startup flow

1. `main.go` embeds `tilesets` and `assets` (`embed.FS`) and loads `tilesets/new.tmx`.
2. `tiled.Load` (`tiled/`) parses the map with `go-tiled`, decodes tileset PNGs, and reads the YAML file named by the map property `interactionsFilename`.
3. `tilemap.BuildFromTiled` (`tilemap/`) produces a `TileMap`: tile instances (position, layer, collision type, animation), named objects, player spawn, and parsed interactions. The `tilemap.Tiled` interface decouples this from the Tiled library.
4. `scenes.NewTilemapScene` creates the ECS world, wires event subscriptions and registers systems. `scenes.LoadScene` spawns tiles, objects, player, the resolv collision space, camera attachment and music.

## Package map

| Package | Role |
| --- | --- |
| `components/` | ECS component types (Transform, Sprite, Object, Movement, Animation, Interaction, State, Text, Tween, Audio…). `components/collision` defines tile collision shapes/masks. |
| `tags/` | donburi tags (Player, Camera, Dialogue, State…) plus resolv tag names (`Interactive`, `Collider`). |
| `archetypes/` | Named component sets (Player, Dialogue, Camera, Interaction…) with `Create(world)`. |
| `factories/` | Functions that build fully-configured entities from archetypes (player, tile, object, camera, music, assets, collision). `factories/dialogue` builds the dialogue box and word-wrapping (has tests). |
| `systems/` | Per-frame logic (see below). |
| `events/` | Typed donburi events: input, interaction, trigger, movement, state change, update. |
| `observers/` | Event subscribers for cross-cutting concerns (current interaction, frame rate). |
| `interactions/` | `Director` runs YAML scripts. `yaml/` holds the schema, `internal/steps/` the step implementations. |
| `sequences/` | Generic `Runnable`/`Sequence`/`RunnableManager` — callback-driven step runner (has tests). |
| `scenes/` | `TilemapScene` (system/event wiring) and `LoadScene` (world population). |
| `tiled/`, `tilemap/` | Map loading and the intermediate map model. |
| `tween/` | Thin wrapper over `gween` for tweened values. |
| `assets/` | Asset constants and a caching `FileSystemAssets` reader. |
| `constants/` | Screen size, tile size (16px), scale (4×), timing, directions. |
| `tilesets/` | Tiled maps (`new.tmx` is the active one), tilesets, sprite sheets, interaction YAML. |
| `web/` | HTML shell for the WASM build. |

## Frame loop

`TilemapScene.Update` publishes `UpdateEvent`, then runs systems in the order registered in `scenes/tilemap.go`:

animation → movement → input → screen input → player movement → player animation → text animation → objects (resolv sync) → filter/music/zoom change → render → **`ProcessEvents` (always last)**

Order matters: events are queued during systems and dispatched at the end so all component data is up to date. Rendering is `systems/render.go`, which sorts sprites/text by layer and draws through a camera into the screen.

Coordinates: a `ScreenContainer` entity scales the world by `constants.Scale`; the camera lives in a `CameraContainer` that is parented to the player so it follows them. Parent/child transforms use donburi's `transform` feature.

## Input → interaction pipeline

1. `systems/input.go` (keyboard) and `systems/screeninput.go` (touch/mouse strokes) publish `events.InputEvent` (`InputMoveUp…`, `InputInteract`).
2. `PlayerMovement` and `OnInteractEvent` subscribe. Interact checks the resolv space in front of the player for an `Interactive` object and publishes `InteractionEvent{Name, Target}`.
3. Separately, when the player finishes a movement step, `OnMovementFinishedForTriggers` publishes `TriggerEvent` if the player is fully inside an interactive object (a "trigger").
4. `Director.OnInteractionEvent` / `OnTriggerEvent` look up the object's name in the YAML (`interactions:` or `triggers:`) and build a `Sequence`. Controls are disabled (input unsubscribed) while it runs and re-enabled on `InteractionFinishedEvent`.

Only one sequence runs at a time (`RunnableManager` rejects a second start).

## Sequences and steps

A `Runnable` has `Run(done func())` and calls `done` when finished — steps can be instant (call `done` immediately) or asynchronous (e.g. dialogue waits for the player; movement waits for the animation). `Sequence` runs its steps in order.

Step types (schema in `interactions/yaml/yaml.go`, construction in `interactions/sequences.go`, implementations in `interactions/internal/steps/`): `debug`, `dialogue`, `despawn`, `state`, `when` (conditions + `steps`/`else`), `teleport`, `filter`, `music`, `camera` (zoom), `movement`.

Game state is a key → int map on the `State` component, modified by `state` steps and read by `when` conditions.

## Authoring content

- **Map**: edit `tilesets/new.tmx` in [Tiled](https://www.mapeditor.org/). Tile properties (`collision`, `layerOffset`, animations, the special `player` tile for spawn) and layer default collision are read in `tiled/tiled.go` / `tilemap/builder.go`. Collision values are listed in `components/collision/collision.go`.
- **Objects**: rectangles in the `Objects` object layer. The object **name** is the key into the YAML and the target for `teleport`/`despawn` (`self` despawns the interacted object). Size is arbitrary, so large objects work as triggers.
- **Interactions**: `tilesets/new.interactions.yaml` (referenced from the map's `interactionsFilename` property). Top-level `interactions:` fire on pressing interact; `triggers:` fire on walking into the object.
- **Audio**: add the file under `assets/audio/` and a constant in `assets/assets.go`.

### Adding a new step type

1. Add the struct and field to `interactions/yaml/yaml.go`.
2. Implement `sequences.Runnable` in `interactions/internal/steps/` (take the `donburi.World`, call `done` when complete).
3. Add a branch in `constructSequence` in `interactions/sequences.go`.

### Adding a new system

1. Write it in `systems/` (typically a `donburi.Query` over required components).
2. Register it in `scenes/tilemap.go` — before `ProcessEvents`, and mind ordering relative to `render`.
3. New entity kinds: add components → archetype in `archetypes/` → factory in `factories/`.

## Conventions and gotchas

- Image/asset reuse matters for memory (especially in WASM) — share `*ebiten.Image`s and cached asset bytes rather than re-creating them.
- Systems are a mix of struct-based (`NewX().Update`) and plain functions; either is fine with the `func(*ecs.ECS)` signature.
- Dialogue and music audio need the audio context entity (`factories.CreateAssets`), configured in `TilemapScene.ConfigureAssets`.

## Testing

Tests exist in `sequences/`, `factories/dialogue/` and `systems/screeninput_test.go`.

Packages importing Ebitengine need native system libraries to compile on Linux, so `go test ./...` fails to build without them. Use `GOOS=windows go test ./...` instead (works from WSL, no cgo required). `GOOS=windows go vet ./...` works the same way.
