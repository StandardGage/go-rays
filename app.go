package main

import (
	"context"
	_ "embed"
	"encoding/base64"
	"fmt"
	"gorays/color"
	"gorays/core"
	"gorays/render"
	"gorays/vec3"
	"math"
	"os"
	"sync"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed models/Suzanne.obj
var suzanneOBJ string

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

	// Scene state (protected by mu)
	sceneObjects []SceneObjectDef
	objContents  map[string]string // OBJ file content by object ID
	environment  string            // "black" | "sky_default" | "sky_outdoor" | "sky_soft" | "sky_sunset"
	nextID       int
}

func NewApp() *App {
	a := &App{
		objContents: make(map[string]string),
		environment: "sky_default",
	}
	a.pauseCond = sync.NewCond(&a.pauseMu)
	return a
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// ─── Presets ─────────────────────────────────────────────────────────────────

// PresetResult returns the full scene state that a preset sets.
type PresetResult struct {
	Objects     []SceneObjectDef `json:"objects"`
	Environment string           `json:"environment"`
	Camera      CameraConfig     `json:"camera"`
}

// LoadPreset replaces the current scene with a named preset and returns it.
// name: "cornell" | "triangle_plane" | "cornell_suzanne"
func (a *App) LoadPreset(name string) (PresetResult, error) {
	var objs []SceneObjectDef
	var env string
	var cam CameraConfig
	// presetOBJContent is non-empty when the preset includes an embedded OBJ object.
	var presetOBJContent string

	switch name {
	case "cornell":
		objs = cornellBoxPreset()
		env = "black"
		cam = CameraConfig{From: [3]float64{2.78, 2.78, -8}, At: [3]float64{2.78, 2.78, 0}, FOV: 40}
	case "triangle_plane":
		objs = trianglePlanePreset()
		env = "sky_outdoor"
		cam = CameraConfig{From: [3]float64{-3, 1.2, -6}, At: [3]float64{0, 0.9, 0}, FOV: 55}
	case "cornell_suzanne":
		objs = cornellSuzannePreset()
		env = "black"
		cam = CameraConfig{From: [3]float64{2.78, 2.78, -8}, At: [3]float64{2.78, 2.78, 0}, FOV: 40}
		presetOBJContent = suzanneOBJ
	default:
		return PresetResult{}, fmt.Errorf("unknown preset: %s", name)
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	// Assign fresh IDs to all preset objects.
	newObjContents := make(map[string]string)
	for i := range objs {
		a.nextID++
		objs[i].ID = fmt.Sprintf("%d", a.nextID)
		if objs[i].Type == "obj" && presetOBJContent != "" {
			newObjContents[objs[i].ID] = presetOBJContent
		}
	}

	a.sceneObjects = objs
	a.objContents = newObjContents
	a.environment = env

	return PresetResult{Objects: objs, Environment: env, Camera: cam}, nil
}

// cornellBoxPreset returns SceneObjectDefs matching the classic Cornell Box.
// All units are in scene-space (~5.5 units across). Camera sits at Z=-8 looking toward Z=0.
// Rect orientation: rotation=(0,0,90) makes edge1 point along +Y (left/right walls);
// rotation=(-90,0,0) makes edge2 point along +Y (back/front walls).
func cornellBoxPreset() []SceneObjectDef {
	white := MaterialConfig{Type: "lambertian", Color: [3]float64{0.73, 0.73, 0.73}}
	return []SceneObjectDef{
		// Area light (ceiling emitter)
		{Type: "rect", Name: "Light", Position: [3]float64{2, 5.54, 0}, Scale: [3]float64{1, 1, 1},
			Size: [3]float64{1.3, 0, 1.05}, Material: MaterialConfig{Type: "emissive", Color: [3]float64{1, 1, 1}, Intensity: 40}},
		// Metal sphere
		{Type: "sphere", Name: "Metal Sphere", Position: [3]float64{1.9, 4.2, 1.9}, Scale: [3]float64{1, 1, 1},
			Radius: 0.9, Material: MaterialConfig{Type: "metal", Color: [3]float64{0.8, 0.8, 0.9}, Fuzz: 0}},
		// White sphere
		{Type: "sphere", Name: "White Sphere", Position: [3]float64{1.9, 0.9, 1.9}, Scale: [3]float64{1, 1, 1},
			Radius: 0.9, Material: white},
		// Glass box
		{Type: "box", Name: "Glass Box", Position: [3]float64{3.5, 0, 3.5}, Scale: [3]float64{1, 1, 1},
			Size: [3]float64{1.2, 3, 1.2}, Rotation: [3]float64{0, 15, 0},
			Material: MaterialConfig{Type: "dielectric", RefIdx: 1.5}},
		// Floor
		{Type: "rect", Name: "Floor", Position: [3]float64{0, 0, -10}, Scale: [3]float64{1, 1, 1},
			Size: [3]float64{5.55, 0, 15.55}, Material: white},
		// Ceiling
		{Type: "rect", Name: "Ceiling", Position: [3]float64{0, 5.55, -10}, Scale: [3]float64{1, 1, 1},
			Size: [3]float64{5.55, 0, 15.55}, Material: white},
		// Left wall (green) — rotation Z+90° rotates edge1 from +X to +Y
		{Type: "rect", Name: "Left Wall (Green)", Position: [3]float64{0, 0, -10}, Scale: [3]float64{1, 1, 1},
			Rotation: [3]float64{0, 0, 90}, Size: [3]float64{5.55, 0, 15.55},
			Material: MaterialConfig{Type: "lambertian", Color: [3]float64{0.12, 0.45, 0.15}}},
		// Right wall (red)
		{Type: "rect", Name: "Right Wall (Red)", Position: [3]float64{5.55, 0, -10}, Scale: [3]float64{1, 1, 1},
			Rotation: [3]float64{0, 0, 90}, Size: [3]float64{5.55, 0, 15.55},
			Material: MaterialConfig{Type: "lambertian", Color: [3]float64{0.65, 0.05, 0.05}}},
		// Back wall — rotation X-90° rotates edge2 from +Z to +Y
		{Type: "rect", Name: "Back Wall", Position: [3]float64{0, 0, 5.55}, Scale: [3]float64{1, 1, 1},
			Rotation: [3]float64{-90, 0, 0}, Size: [3]float64{5.55, 0, 5.55},
			Material: white},
		// Front wall (behind camera, closes the box)
		{Type: "rect", Name: "Front Wall", Position: [3]float64{0, 0, -10}, Scale: [3]float64{1, 1, 1},
			Rotation: [3]float64{-90, 0, 0}, Size: [3]float64{5.55, 0, 5.55},
			Material: white},
	}
}

// cornellSuzannePreset returns Cornell Box walls/light with Suzanne center-stage.
func cornellSuzannePreset() []SceneObjectDef {
	white := MaterialConfig{Type: "lambertian", Color: [3]float64{0.73, 0.73, 0.73}}
	return []SceneObjectDef{
		// Area light (ceiling emitter)
		{Type: "rect", Name: "Light", Position: [3]float64{2, 5.54, 0}, Scale: [3]float64{1, 1, 1},
			Size: [3]float64{1.3, 0, 1.05}, Material: MaterialConfig{Type: "emissive", Color: [3]float64{1, 1, 1}, Intensity: 40}},
		// Suzanne — normalized to unit extent by LoadOBJ, scaled to 2 units, centered in the box
		{Type: "obj", Name: "Suzanne", Position: [3]float64{2.78, 2.6, 2.78}, Scale: [3]float64{2, 2, 2},
			Rotation: [3]float64{0, 180, 0}, SmoothShading: true,
			Material: MaterialConfig{Type: "lambertian", Color: [3]float64{0.8, 0.55, 0.2}}},
		// Floor
		{Type: "rect", Name: "Floor", Position: [3]float64{0, 0, -10}, Scale: [3]float64{1, 1, 1},
			Size: [3]float64{5.55, 0, 15.55}, Material: white},
		// Ceiling
		{Type: "rect", Name: "Ceiling", Position: [3]float64{0, 5.55, -10}, Scale: [3]float64{1, 1, 1},
			Size: [3]float64{5.55, 0, 15.55}, Material: white},
		// Left wall (green)
		{Type: "rect", Name: "Left Wall (Green)", Position: [3]float64{0, 0, -10}, Scale: [3]float64{1, 1, 1},
			Rotation: [3]float64{0, 0, 90}, Size: [3]float64{5.55, 0, 15.55},
			Material: MaterialConfig{Type: "lambertian", Color: [3]float64{0.12, 0.45, 0.15}}},
		// Right wall (red)
		{Type: "rect", Name: "Right Wall (Red)", Position: [3]float64{5.55, 0, -10}, Scale: [3]float64{1, 1, 1},
			Rotation: [3]float64{0, 0, 90}, Size: [3]float64{5.55, 0, 15.55},
			Material: MaterialConfig{Type: "lambertian", Color: [3]float64{0.65, 0.05, 0.05}}},
		// Back wall
		{Type: "rect", Name: "Back Wall", Position: [3]float64{0, 0, 5.55}, Scale: [3]float64{1, 1, 1},
			Rotation: [3]float64{-90, 0, 0}, Size: [3]float64{5.55, 0, 5.55},
			Material: white},
		// Front wall
		{Type: "rect", Name: "Front Wall", Position: [3]float64{0, 0, -10}, Scale: [3]float64{1, 1, 1},
			Rotation: [3]float64{-90, 0, 0}, Size: [3]float64{5.55, 0, 5.55},
			Material: white},
	}
}

// trianglePlanePreset returns SceneObjectDefs matching the open-air Triangle Plane scene.
func trianglePlanePreset() []SceneObjectDef {
	return []SceneObjectDef{
		// Ground plane
		{Type: "plane", Name: "Ground", Scale: [3]float64{1, 1, 1},
			Material: MaterialConfig{Type: "lambertian", Color: [3]float64{0.3, 0.7, 0.3}}},
		// Triangle (world-space vertices stored directly)
		{Type: "triangle", Name: "Triangle", Scale: [3]float64{1, 1, 1},
			Vertices: [3][3]float64{{-0.6, 0, 0.2}, {0.6, 0, 0.2}, {0, 1.2, 0.2}},
			Material: MaterialConfig{Type: "lambertian", Color: [3]float64{0.2, 0.6, 0.9}}},
		// Orange box
		{Type: "box", Name: "Orange Box", Position: [3]float64{-2, 0, -0.2}, Scale: [3]float64{1, 1, 1},
			Size: [3]float64{0.8, 0.8, 0.8}, Rotation: [3]float64{0, 20, 0},
			Material: MaterialConfig{Type: "lambertian", Color: [3]float64{0.85, 0.35, 0.25}}},
		// Metal sphere
		{Type: "sphere", Name: "Metal Sphere", Position: [3]float64{1.7, 0.5, 0.2}, Scale: [3]float64{1, 1, 1},
			Radius: 0.5, Material: MaterialConfig{Type: "metal", Color: [3]float64{0.9, 0.9, 0.95}, Fuzz: 0.05}},
	}
}

// ─── Scene object management ─────────────────────────────────────────────────

func (a *App) GetSceneObjects() []SceneObjectDef {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make([]SceneObjectDef, len(a.sceneObjects))
	copy(out, a.sceneObjects)
	return out
}

func (a *App) GetEnvironment() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.environment
}

func (a *App) SetEnvironment(env string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.environment = env
}

func (a *App) AddBuiltinObject(objType string) SceneObjectDef {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.nextID++
	id := fmt.Sprintf("%d", a.nextID)

	gray := MaterialConfig{Type: "lambertian", Color: [3]float64{0.5, 0.5, 0.5}}

	var def SceneObjectDef
	switch objType {
	case "sphere":
		def = SceneObjectDef{
			ID:       id,
			Type:     "sphere",
			Name:     fmt.Sprintf("Sphere %d", a.nextID),
			Position: [3]float64{0, 0.5, 0},
			Scale:    [3]float64{1, 1, 1},
			Radius:   0.5,
			Material: gray,
		}
	case "box":
		def = SceneObjectDef{
			ID:       id,
			Type:     "box",
			Name:     fmt.Sprintf("Box %d", a.nextID),
			Position: [3]float64{0, 0, 0},
			Scale:    [3]float64{1, 1, 1},
			Size:     [3]float64{1, 1, 1},
			Material: gray,
		}
	case "plane":
		def = SceneObjectDef{
			ID:       id,
			Type:     "plane",
			Name:     fmt.Sprintf("Plane %d", a.nextID),
			Position: [3]float64{0, 0, 0},
			Scale:    [3]float64{1, 1, 1},
			Material: MaterialConfig{Type: "lambertian", Color: [3]float64{0.3, 0.6, 0.3}},
		}
	case "rect":
		def = SceneObjectDef{
			ID:       id,
			Type:     "rect",
			Name:     fmt.Sprintf("Rect %d", a.nextID),
			Position: [3]float64{0, 0, 0},
			Scale:    [3]float64{1, 1, 1},
			Size:     [3]float64{1, 0, 1}, // Size[0]=width, Size[1]=height (Z)
			Material: MaterialConfig{Type: "lambertian", Color: [3]float64{0.8, 0.8, 0.8}},
		}
	default:
		def = SceneObjectDef{
			ID:       id,
			Type:     "sphere",
			Name:     fmt.Sprintf("Object %d", a.nextID),
			Position: [3]float64{0, 0.5, 0},
			Scale:    [3]float64{1, 1, 1},
			Radius:   0.5,
			Material: gray,
		}
	}

	a.sceneObjects = append(a.sceneObjects, def)
	return def
}

func (a *App) OpenAndAddObjFile() (SceneObjectDef, error) {
	path, err := wailsRuntime.OpenFileDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "Open OBJ File",
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "OBJ Files (*.obj)", Pattern: "*.obj"},
		},
	})
	if err != nil {
		return SceneObjectDef{}, err
	}
	if path == "" {
		return SceneObjectDef{}, fmt.Errorf("cancelled")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return SceneObjectDef{}, fmt.Errorf("read file: %w", err)
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	a.nextID++
	id := fmt.Sprintf("%d", a.nextID)

	// Extract filename without extension for the default name.
	name := path
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '/' || path[i] == '\\' {
			name = path[i+1:]
			break
		}
	}
	if dot := len(name) - 4; dot > 0 && name[dot:] == ".obj" {
		name = name[:dot]
	}

	def := SceneObjectDef{
		ID:       id,
		Type:     "obj",
		Name:     name,
		Position: [3]float64{0, 0, 0},
		Scale:    [3]float64{1, 1, 1},
		Material: MaterialConfig{Type: "lambertian", Color: [3]float64{0.7, 0.7, 0.7}},
	}

	a.objContents[id] = string(data)
	a.sceneObjects = append(a.sceneObjects, def)
	return def, nil
}

func (a *App) UpdateObject(def SceneObjectDef) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for i, obj := range a.sceneObjects {
		if obj.ID == def.ID {
			a.sceneObjects[i] = def
			return
		}
	}
}

func (a *App) GetOBJContent(id string) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.objContents[id]
}

func (a *App) RemoveObject(id string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for i, obj := range a.sceneObjects {
		if obj.ID == id {
			a.sceneObjects = append(a.sceneObjects[:i], a.sceneObjects[i+1:]...)
			delete(a.objContents, id)
			return
		}
	}
}

// ReplaceScene atomically replaces the full scene object list (used by JS undo).
func (a *App) ReplaceScene(objects []SceneObjectDef) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.sceneObjects = objects
}

// DuplicateObject creates an independent copy of the supplied def with a new ID.
// The caller passes the current JS-side def so Go always uses the latest values
// rather than its own potentially-stale copy (avoids async UpdateObject races).
func (a *App) DuplicateObject(src SceneObjectDef) (SceneObjectDef, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	// Upsert the source def so Go state stays in sync with the JS-side version.
	found := false
	for i, obj := range a.sceneObjects {
		if obj.ID == src.ID {
			a.sceneObjects[i] = src
			found = true
			break
		}
	}
	if !found {
		return SceneObjectDef{}, fmt.Errorf("object %s not found", src.ID)
	}
	newDef := src // arrays are value types in Go — this is a true deep copy
	a.nextID++
	newDef.ID = fmt.Sprintf("%d", a.nextID)
	newDef.Name = src.Name + " (copy)"
	if src.Type == "obj" {
		if content, ok := a.objContents[src.ID]; ok {
			a.objContents[newDef.ID] = content
		}
	}
	a.sceneObjects = append(a.sceneObjects, newDef)
	return newDef, nil
}

// ─── Rendering ───────────────────────────────────────────────────────────────

type RenderConfig struct {
	Width           int          `json:"width"`
	Height          int          `json:"height"`
	SamplesPerPixel int          `json:"samplesPerPixel"`
	MaxDepth        int          `json:"maxDepth"`
	TileSize        int          `json:"tileSize"`
	Camera          CameraConfig `json:"camera"`
}

type TileEvent struct {
	X0     int    `json:"x0"`
	Y0     int    `json:"y0"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	RGBA   string `json:"rgba"`
}

type RenderInfo struct {
	Width      int    `json:"width"`
	Height     int    `json:"height"`
	TotalTiles int    `json:"totalTiles"`
	Error      string `json:"error,omitempty"`
}

func (a *App) StartRender(config RenderConfig) RenderInfo {
	a.mu.Lock()
	if a.rendering {
		a.mu.Unlock()
		return RenderInfo{Error: "already rendering"}
	}
	a.rendering = true
	a.lastGBuf = nil
	renderCtx, cancel := context.WithCancel(a.ctx)
	a.cancelRender = cancel

	// Snapshot scene state under lock
	objects := make([]SceneObjectDef, len(a.sceneObjects))
	copy(objects, a.sceneObjects)
	contents := make(map[string]string, len(a.objContents))
	for k, v := range a.objContents {
		contents[k] = v
	}
	env := a.environment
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

	// Build scene from current objects.
	sc, err := buildSceneFromObjects(objects, contents, env)
	if err != nil {
		a.mu.Lock()
		a.rendering = false
		a.cancelRender = nil
		a.mu.Unlock()
		cancel()
		return RenderInfo{Error: err.Error()}
	}

	// Camera — apply defaults if zero.
	cam := config.Camera
	from := vec3.New(cam.From[0], cam.From[1], cam.From[2])
	at := vec3.New(cam.At[0], cam.At[1], cam.At[2])
	fov := cam.FOV
	if from == (vec3.Vec3{}) && at == (vec3.Vec3{}) {
		from = vec3.New(-3, 1.2, -6)
		at = vec3.New(0, 0.9, 0)
	}
	if fov <= 0 {
		fov = 55
	}
	aspectRatio := float64(config.Width) / float64(config.Height)
	camera := core.NewCameraSimple(from, at, fov, aspectRatio)

	r := render.NewRenderer(config.Width, config.Height, config.SamplesPerPixel, config.MaxDepth, 2)
	r.TileSize = config.TileSize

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
