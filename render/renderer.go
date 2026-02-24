package render

import (
	"context"
	"fmt"
	"gorays/color"
	"gorays/core"
	"gorays/scene"
	"gorays/vec3"
	"math"
	"math/rand"
	"os"
	"runtime"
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
	// PauseGate, if non-nil, is called by each worker between tiles.
	// It should block while rendering is paused and return when resumed.
	PauseGate func()
}

// renders the scene using multiple workers and tiles
func (r Renderer) Render(camera core.Camera, sc scene.Scene) []color.Color {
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
				r.renderTile(pixels, camera, &sc, tile, rng)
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
	sc *scene.Scene,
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
					col = col.Add(RayColorRR(ray, sc, r.MaxDepth, r.MaxLightDepth, rng))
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

// TileResult contains the rendered pixel data for a completed tile.
type TileResult struct {
	X0, Y0, X1, Y1 int
	Pixels          []color.Color // (X1-X0)*(Y1-Y0) pixels, row-major within tile
}

// TileCompleteFunc is called each time a tile finishes rendering.
type TileCompleteFunc func(result TileResult)

// RenderWithCallback renders the scene and invokes onTile after each tile completes.
// The context can be cancelled to stop dispatching new tiles; in-progress tiles will finish.
func (r Renderer) RenderWithCallback(ctx context.Context, camera core.Camera, sc scene.Scene, onTile TileCompleteFunc) []color.Color {
	pixels := make([]color.Color, r.Width*r.Height)

	tiles := r.makeTiles()
	jobs := make(chan Tile)
	var completed uint32

	fmt.Fprintf(os.Stderr, "Starting render: %d tiles, %d workers [%s/%s]\n",
		len(tiles), r.NumWorkers, runtime.GOOS, runtime.GOARCH)
	start := time.Now()

	// Workers
	var wg sync.WaitGroup
	for w := 0; w < r.NumWorkers; w++ {
		wg.Add(1)
		go func(workerId int) {
			defer wg.Done()
			rng := rand.New(rand.NewSource(time.Now().UnixNano() + int64(workerId)))

			for tile := range jobs {
				func() {
					defer func() {
						if rec := recover(); rec != nil {
							fmt.Fprintf(os.Stderr, "Panic in tile (%d,%d)-(%d,%d): %v\n",
								tile.X0, tile.Y0, tile.X1, tile.Y1, rec)
						}
					}()
					r.renderTile(pixels, camera, &sc, tile, rng)
				}()
				atomic.AddUint32(&completed, 1)

				if onTile != nil {
					tw := tile.X1 - tile.X0
					th := tile.Y1 - tile.Y0
					tilePx := make([]color.Color, tw*th)
					for ty := 0; ty < th; ty++ {
						for tx := 0; tx < tw; tx++ {
							tilePx[ty*tw+tx] = pixels[(tile.Y0+ty)*r.Width+(tile.X0+tx)]
						}
					}
					onTile(TileResult{
						X0: tile.X0, Y0: tile.Y0,
						X1: tile.X1, Y1: tile.Y1,
						Pixels: tilePx,
					})
				}

				// Block here (between tiles) while rendering is paused.
				if r.PauseGate != nil {
					r.PauseGate()
				}
			}
		}(w)
	}

	// Progress logger
	go func() {
		total := uint32(len(tiles))
		for {
			select {
			case <-ctx.Done():
				fmt.Fprintf(os.Stderr, "\n")
				return
			default:
			}
			done := atomic.LoadUint32(&completed)
			fmt.Fprintf(os.Stderr, "\rProgress: %d / %d tiles", done, total)
			if done >= total {
				fmt.Fprintln(os.Stderr)
				return
			}
			time.Sleep(500 * time.Millisecond)
		}
	}()

	// Dispatch tiles (cancellable)
dispatch:
	for _, tile := range tiles {
		select {
		case <-ctx.Done():
			break dispatch
		case jobs <- tile:
		}
	}
	close(jobs)
	wg.Wait()

	if ctx.Err() != nil {
		fmt.Fprintf(os.Stderr, "Render cancelled after %v (%d/%d tiles)\n",
			time.Since(start), atomic.LoadUint32(&completed), uint32(len(tiles)))
	} else {
		fmt.Fprintf(os.Stderr, "Render finished in %v\n", time.Since(start))
	}

	return pixels
}

// GBuffers holds per-pixel surface normals and albedos captured during rendering.
// Used by the denoiser as edge-stopping guides so it can distinguish geometry
// boundaries from Monte Carlo noise.
type GBuffers struct {
	Normals []vec3.Vec3
	Albedos []color.Color
	Width   int
	Height  int
}

func (g *GBuffers) normalAt(x, y int) vec3.Vec3 {
	if x < 0 {
		x = 0
	}
	if x >= g.Width {
		x = g.Width - 1
	}
	if y < 0 {
		y = 0
	}
	if y >= g.Height {
		y = g.Height - 1
	}
	return g.Normals[y*g.Width+x]
}

func (g *GBuffers) albedoAt(x, y int) color.Color {
	if x < 0 {
		x = 0
	}
	if x >= g.Width {
		x = g.Width - 1
	}
	if y < 0 {
		y = 0
	}
	if y >= g.Height {
		y = g.Height - 1
	}
	return g.Albedos[y*g.Width+x]
}

// RenderGBuffers does a fast single-sample primary-ray pass to capture per-pixel
// normals and albedos. This is very cheap (~1 BVH traversal per pixel) and should
// be run after the full render completes to populate G-buffers for denoising.
func (r Renderer) RenderGBuffers(camera core.Camera, sc scene.Scene) GBuffers {
	normals := make([]vec3.Vec3, r.Width*r.Height)
	albedos := make([]color.Color, r.Width*r.Height)

	var wg sync.WaitGroup
	rowCh := make(chan int, r.Height)
	for i := 0; i < r.NumWorkers; i++ {
		wg.Add(1)
		workerRng := rand.New(rand.NewSource(int64(i) * 99991))
		go func(rng *rand.Rand) {
			defer wg.Done()
			for y := range rowCh {
				for x := 0; x < r.Width; x++ {
					u := (float64(x) + 0.5) / float64(r.Width)
					v := (float64(y) + 0.5) / float64(r.Height)
					ray := camera.GetRay(u, v)
					normals[y*r.Width+x], albedos[y*r.Width+x] = RayGBuffer(ray, &sc, rng)
				}
			}
		}(workerRng)
	}
	for y := 0; y < r.Height; y++ {
		rowCh <- y
	}
	close(rowCh)
	wg.Wait()

	return GBuffers{Normals: normals, Albedos: albedos, Width: r.Width, Height: r.Height}
}

// NewRenderer creates a renderer with sensible defaults.
// width, height: image dimensions
// samplesPerPixel: number of samples per pixel (default: 100)
// maxDepth: maximum ray bounce depth (default: 30)
// maxLightDepth: maximum light sampling depth (default: 2)
func NewRenderer(width, height int, samplesPerPixel, maxDepth, maxLightDepth int) Renderer {
	if samplesPerPixel <= 0 {
		samplesPerPixel = 100
	}
	if maxDepth <= 0 {
		maxDepth = 30
	}
	if maxLightDepth <= 0 {
		maxLightDepth = 2
	}

	return Renderer{
		Width:           width,
		Height:          height,
		SamplesPerPixel: samplesPerPixel,
		MaxDepth:        maxDepth,
		MaxLightDepth:   maxLightDepth,
		TileSize:        8,
		NumWorkers:      runtime.NumCPU(),
	}
}

// NewRendererDefault creates a renderer with all default values.
// width, height: image dimensions
func NewRendererDefault(width, height int) Renderer {
	return NewRenderer(width, height, 100, 30, 2)
}
