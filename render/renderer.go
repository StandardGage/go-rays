package render

import (
	"fmt"
	"gorays/color"
	"gorays/core"
	"gorays/scene"
	"gorays/vec3"
	"math"
	"math/rand"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

type Tile struct {
	X0, Y0 int
	X1, Y1 int
}

type Renderer struct {
	Width, Height   int
	SamplesPerPixel int
	MaxDepth        int
	MaxLightDepth   int
	TileSize        int
	NumWorkers      int
}

// renders the scene using multiple workers and tiles
func (r Renderer) Render(camera core.Camera, scene scene.Scene) []color.Color {
	pixels := make([]color.Color, r.Width*r.Height)

	tiles := r.makeTiles()
	jobs := make(chan Tile)
	var completed uint32

	fmt.Fprintf(os.Stderr, "Starting render with %d tiles using %d workers...\n", len(tiles), r.NumWorkers)
	start := time.Now()

	// Workers
	var wg sync.WaitGroup
	for w := 0; w < r.NumWorkers; w++ {
		wg.Add(1)
		go func(workerId int) {
			defer wg.Done()
			rng := rand.New(rand.NewSource(time.Now().UnixNano() + int64(workerId)))

			for tile := range jobs {
				r.renderTile(pixels, camera, scene, tile, rng)
				atomic.AddUint32(&completed, 1)
			}
		}(w)
	}

	// Progress logger
	go func() {
		total := uint32(len(tiles))
		for {
			done := atomic.LoadUint32(&completed)
			fmt.Fprintf(os.Stderr, "\rProgress: %d / %d tiles", done, total)
			if done >= total {
				fmt.Fprintln(os.Stderr)
				return
			}
			time.Sleep(500 * time.Millisecond)
		}
	}()

	// Dispatch tiles
	for _, tile := range tiles {
		jobs <- tile
	}
	close(jobs)
	wg.Wait()

	fmt.Fprintf(os.Stderr, "Render finished in %v\n", time.Since(start))

	return pixels
}

// renderTile renders a single tile of pixels
func (r Renderer) renderTile(
	pixels []color.Color,
	camera core.Camera,
	scene scene.Scene,
	tile Tile,
	rng *rand.Rand,
) {
	for y := tile.Y0; y < tile.Y1; y++ {
		for x := tile.X0; x < tile.X1; x++ {
			var col color.Color
			n := int(math.Sqrt(float64(r.SamplesPerPixel)))
			for i := 0; i < n; i++ {
				for j := 0; j < n; j++ {
					u := (float64(x) + (float64(i)+rng.Float64())/float64(n)) / float64(r.Width)
					v := (float64(y) + (float64(j)+rng.Float64())/float64(n)) / float64(r.Height)

					ray := camera.GetRay(u, v)
					col = col.Add(RayColorRR(ray, scene, r.MaxDepth, r.MaxLightDepth, rng))
				}
			}
			col = col.DivScalar(float64(n * n))
			col = ClampFireflies(col, 5.0)

			// Gamma correction γ=2.0
			col = vec3.New(
				math.Sqrt(col.X),
				math.Sqrt(col.Y),
				math.Sqrt(col.Z),
			)

			pixels[y*r.Width+x] = col
		}
	}
}

// splits the image into tiles for multi-threaded rendering
func (r Renderer) makeTiles() []Tile {
	var tiles []Tile

	for y := 0; y < r.Height; y += r.TileSize {
		for x := 0; x < r.Width; x += r.TileSize {
			x1 := min(x+r.TileSize, r.Width)
			y1 := min(y+r.TileSize, r.Height)
			tiles = append(tiles, Tile{
				X0: x,
				Y0: y,
				X1: x1,
				Y1: y1,
			})
		}
	}
	return tiles
}
