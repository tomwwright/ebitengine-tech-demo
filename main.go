package main

import (
	"embed"
	"flag"
	"fmt"
	_ "image/png"
	"log"
	"os"
	"runtime"
	"runtime/pprof"

	"github.com/tomwwright/ebitengine-tech-demo/constants"
	"github.com/tomwwright/ebitengine-tech-demo/scenes"
	"github.com/tomwwright/ebitengine-tech-demo/tiled"
	"github.com/tomwwright/ebitengine-tech-demo/tilemap"

	"image"

	"github.com/hajimehoshi/ebiten/v2"
)

//go:embed tilesets assets
var files embed.FS

type Scene interface {
	Update()
	Draw(screen *ebiten.Image)
}

type Game struct {
	bounds image.Rectangle
	scene  Scene
}

var cpuprofile = flag.String("cpuprofile", "", "write cpu profile to `file`")
var memprofile = flag.String("memprofile", "", "write memory profile to `file`")

func NewGame() *Game {

	dir, _ := files.ReadDir("tilesets")
	fmt.Printf("%+v\n", dir)

	filename := "tilesets/new.tmx"

	t, err := tiled.Load(filename, tiled.WithFiles(files))
	if err != nil {
		panic(fmt.Errorf("failed to load tilemap from %s: %w", filename, err))
	}

	world := tilemap.BuildFromTiled(t)

	scene, err := scenes.NewTilemapScene()
	if err != nil {
		panic(fmt.Sprintf("failed to create scene: %v", err))
	}

	scene.ConfigureAssets(files)

	err = scenes.LoadScene(world, scene)
	if err != nil {
		panic(fmt.Errorf("failed to load scene: %w", filename, err))
	}

	// tilemap, err := tilemap.LoadTilemap(files, filename)
	// if err != nil {
	// 	panic(fmt.Errorf("failed to load tilemap from %s: %w", filename, err))
	// }

	// scene, err = scenes.NewTilemapScene()
	// if err != nil {
	// 	panic(fmt.Sprintf("failed to load scene: %v", err))
	// }

	// scenes.LoadTilemapIntoTilemapScene(tilemap, scene)

	g := &Game{
		bounds: image.Rectangle{},
		scene:  scene,
	}

	return g
}

func (g *Game) Update() error {
	g.scene.Update()
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Clear()
	g.scene.Draw(screen)
}

func (g *Game) Layout(width, height int) (int, int) {
	g.bounds = image.Rect(0, 0, width, height)
	return width, height
}

func main() {

	// cpu profiling

	flag.Parse()
	if *cpuprofile != "" {
		f, err := os.Create(*cpuprofile)
		if err != nil {
			log.Fatal("could not create CPU profile: ", err)
		}
		defer f.Close() // error handling omitted for example
		if err := pprof.StartCPUProfile(f); err != nil {
			log.Fatal("could not start CPU profile: ", err)
		}
		defer pprof.StopCPUProfile()
	}

	ebiten.SetWindowSize(constants.ScreenWidth, constants.ScreenHeight)
	ebiten.SetWindowTitle("Hello, World!")
	if err := ebiten.RunGame(NewGame()); err != nil {
		log.Fatal(err)
	}

	if *memprofile != "" {
		f, err := os.Create(*memprofile)
		if err != nil {
			log.Fatal("could not create memory profile: ", err)
		}
		defer f.Close() // error handling omitted for example
		runtime.GC()    // get up-to-date statistics
		// Lookup("allocs") creates a profile similar to go test -memprofile.
		// Alternatively, use Lookup("heap") for a profile
		// that has inuse_space as the default index.
		if err := pprof.Lookup("allocs").WriteTo(f, 0); err != nil {
			log.Fatal("could not write memory profile: ", err)
		}
	}
}
