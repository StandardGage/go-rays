package main

import (
	"context"
	"encoding/base64"
	"fmt"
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
}

func NewApp() *App {
	return &App{}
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

	go func() {
		defer func() {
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

		r.RenderWithCallback(renderCtx, camera, sc, func(result render.TileResult) {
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
	defer a.mu.Unlock()
	if a.cancelRender != nil {
		a.cancelRender()
	}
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
