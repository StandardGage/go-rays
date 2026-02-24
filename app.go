package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"gorays/color"
	"gorays/core"
	"gorays/render"
	"gorays/scene"
	"gorays/vec3"
	"math"
	"os"
	"sync"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx          context.Context
	mu           sync.Mutex
	rendering    bool
	cancelRender context.CancelFunc
	lastPixels   []color.Color
	lastGBuf     *render.GBuffers
	lastWidth    int
	lastHeight   int

	pauseMu   sync.Mutex
	pauseCond *sync.Cond
	paused    bool
}

func NewApp() *App {
	a := &App{}
	a.pauseCond = sync.NewCond(&a.pauseMu)
	return a
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

type RenderConfig struct {
	Width           int    `json:"width"`
	Height          int    `json:"height"`
	SamplesPerPixel int    `json:"samplesPerPixel"`
	MaxDepth        int    `json:"maxDepth"`
	Scene           string `json:"scene"`
	TileSize        int    `json:"tileSize"`
}

type TileEvent struct {
	X0     int    `json:"x0"`
	Y0     int    `json:"y0"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	RGBA   string `json:"rgba"`
}

type RenderInfo struct {
	Width      int `json:"width"`
	Height     int `json:"height"`
	TotalTiles int `json:"totalTiles"`
}

func (a *App) StartRender(config RenderConfig) RenderInfo {
	a.mu.Lock()
	if a.rendering {
		a.mu.Unlock()
		return RenderInfo{}
	}
	a.rendering = true
	a.lastGBuf = nil
	renderCtx, cancel := context.WithCancel(a.ctx)
	a.cancelRender = cancel
	a.mu.Unlock()

	if config.Width <= 0 {
		config.Width = 400
	}
	if config.Height <= 0 {
		config.Height = 400
	}
	if config.SamplesPerPixel <= 0 {
		config.SamplesPerPixel = 100
	}
	if config.MaxDepth <= 0 {
		config.MaxDepth = 30
	}
	if config.TileSize <= 0 {
		config.TileSize = 16
	}

	r := render.NewRenderer(
		config.Width, config.Height,
		config.SamplesPerPixel, config.MaxDepth, 2,
	)
	r.TileSize = config.TileSize

	aspectRatio := float64(config.Width) / float64(config.Height)
	var camera core.Camera
	var sc scene.Scene
	switch config.Scene {
	case "cornell":
		camera, sc = buildCornellBox(aspectRatio)
	default:
		camera, sc = buildTrianglePlane(aspectRatio)
	}

	tilesX := int(math.Ceil(float64(config.Width) / float64(config.TileSize)))
	tilesY := int(math.Ceil(float64(config.Height) / float64(config.TileSize)))
	totalTiles := tilesX * tilesY

	info := RenderInfo{
		Width:      config.Width,
		Height:     config.Height,
		TotalTiles: totalTiles,
	}

	imgHeight := config.Height

	fmt.Fprintf(os.Stderr, "Scene: World=%v, Env=%v, Lights=%d\n", sc.World != nil, sc.Environment != nil, len(sc.Lights))

	r.PauseGate = func() {
		a.pauseMu.Lock()
		for a.paused {
			a.pauseCond.Wait()
		}
		a.pauseMu.Unlock()
	}

	go func() {
		defer func() {
			// Unblock any paused workers before marking render as done.
			a.pauseMu.Lock()
			a.paused = false
			a.pauseCond.Broadcast()
			a.pauseMu.Unlock()

			if rec := recover(); rec != nil {
				fmt.Fprintf(os.Stderr, "Render panic: %v\n", rec)
				wailsRuntime.EventsEmit(a.ctx, "render:error", fmt.Sprintf("%v", rec))
			}
			a.mu.Lock()
			a.rendering = false
			a.cancelRender = nil
			a.mu.Unlock()
			wailsRuntime.EventsEmit(a.ctx, "render:complete", nil)
		}()

		pixels := r.RenderWithCallback(renderCtx, camera, sc, func(result render.TileResult) {
			tw := result.X1 - result.X0
			th := result.Y1 - result.Y0
			rgba := make([]byte, tw*th*4)

			for ty := 0; ty < th; ty++ {
				srcRow := ty
				dstRow := th - 1 - ty
				for tx := 0; tx < tw; tx++ {
					c := result.Pixels[srcRow*tw+tx]
					idx := (dstRow*tw + tx) * 4
					rgba[idx+0] = clampByte(c.X)
					rgba[idx+1] = clampByte(c.Y)
					rgba[idx+2] = clampByte(c.Z)
					rgba[idx+3] = 255
				}
			}

			evt := TileEvent{
				X0:     result.X0,
				Y0:     imgHeight - result.Y1,
				Width:  tw,
				Height: th,
				RGBA:   base64.StdEncoding.EncodeToString(rgba),
			}
			wailsRuntime.EventsEmit(a.ctx, "tile:complete", evt)
		})

		// Capture G-buffers for guided denoising (fast: 1 ray/pixel, no bouncing).
		// Only do this when the render completed normally, not when cancelled.
		var gbuf *render.GBuffers
		if renderCtx.Err() == nil {
			g := r.RenderGBuffers(camera, sc)
			gbuf = &g
		}

		a.mu.Lock()
		a.lastPixels = pixels
		a.lastGBuf = gbuf
		a.lastWidth = config.Width
		a.lastHeight = config.Height
		a.mu.Unlock()
	}()

	return info
}

func (a *App) IsRendering() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.rendering
}

func (a *App) StopRender() {
	a.mu.Lock()
	if a.cancelRender != nil {
		a.cancelRender()
	}
	a.mu.Unlock()

	// Unblock paused workers so they notice the cancelled context and exit.
	a.pauseMu.Lock()
	a.paused = false
	a.pauseCond.Broadcast()
	a.pauseMu.Unlock()
}

func (a *App) PauseRender() {
	a.mu.Lock()
	rendering := a.rendering
	a.mu.Unlock()
	if !rendering {
		return
	}
	a.pauseMu.Lock()
	a.paused = true
	a.pauseMu.Unlock()
}

func (a *App) ResumeRender() {
	a.pauseMu.Lock()
	a.paused = false
	a.pauseCond.Broadcast()
	a.pauseMu.Unlock()
}

// ApplyDenoise runs the selected denoiser on the last rendered image.
// method: "bilateral" or "nlm"
func (a *App) ApplyDenoise(method string) bool {
	a.mu.Lock()
	if a.rendering || a.lastPixels == nil {
		a.mu.Unlock()
		return false
	}
	pixels := a.lastPixels
	gbuf := a.lastGBuf
	width := a.lastWidth
	height := a.lastHeight
	a.mu.Unlock()

	var denoised []color.Color
	switch method {
	case "none":
		denoised = pixels
	case "oidn":
		d, err := render.DenoiseOIDN(pixels, width, height, gbuf)
		if err != nil {
			wailsRuntime.EventsEmit(a.ctx, "render:error", "OIDN: "+err.Error())
			return false
		}
		denoised = d
	case "nlm", "atrous":
		opts := render.DefaultATrousOptions()
		opts.GBuf = gbuf
		denoised = render.Denoise(pixels, width, height, opts)
	default:
		denoised = render.Denoise(pixels, width, height, render.DefaultBilateralOptions())
	}

	tileSize := 16
	for y0 := 0; y0 < height; y0 += tileSize {
		for x0 := 0; x0 < width; x0 += tileSize {
			x1 := min(x0+tileSize, width)
			y1 := min(y0+tileSize, height)
			tw := x1 - x0
			th := y1 - y0
			rgba := make([]byte, tw*th*4)

			for ty := 0; ty < th; ty++ {
				srcRow := ty
				dstRow := th - 1 - ty
				for tx := 0; tx < tw; tx++ {
					c := denoised[(y0+srcRow)*width+(x0+tx)]
					idx := (dstRow*tw + tx) * 4
					rgba[idx+0] = clampByte(c.X)
					rgba[idx+1] = clampByte(c.Y)
					rgba[idx+2] = clampByte(c.Z)
					rgba[idx+3] = 255
				}
			}

			evt := TileEvent{
				X0:     x0,
				Y0:     height - y1,
				Width:  tw,
				Height: th,
				RGBA:   base64.StdEncoding.EncodeToString(rgba),
			}
			wailsRuntime.EventsEmit(a.ctx, "tile:complete", evt)
		}
	}

	return true
}

func clampByte(v float64) byte {
	i := int(255.999 * v)
	if i < 0 {
		return 0
	}
	if i > 255 {
		return 255
	}
	return byte(i)
}

func buildCornellBox(aspectRatio float64) (core.Camera, scene.Scene) {
	camera := core.NewCameraSimple(
		vec3.New(278, 278, -800),
		vec3.New(278, 278, 0),
		40, aspectRatio,
	)
	objects, _ := createCornellBox()
	sc := scene.NewScene(objects, scene.BlackEnvironment())
	return camera, sc
}

func buildTrianglePlane(aspectRatio float64) (core.Camera, scene.Scene) {
	camera := core.NewCameraSimple(
		vec3.New(-3, 1.2, -6),
		vec3.New(0, 0.9, 0),
		55, aspectRatio,
	)
	objects, _ := createTrianglePlaneScene()
	sky := scene.OutdoorDayOptions()
	sky.SunDirection = vec3.New(0.20, 0.30, 0.93).Normalize()
	sc := scene.NewScene(objects, scene.NewSkyEnvironment(sky))
	return camera, sc
}
