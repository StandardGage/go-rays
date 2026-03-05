# go-rays

A Monte Carlo path tracer with a real-time GUI, built in Go with a [Wails v2](https://wails.io/) desktop frontend.

## Features

- **MIS path tracing** — multiple importance sampling combining next-event estimation (area lights + sun) with BSDF sampling
- **Tile-based multithreaded rendering** with live preview (tiles stream to the canvas as they finish)
- **Pause / resume** rendering mid-frame
- **Denoising** — Intel OIDN, A-Trous wavelet, and bilateral filter
- **Scene builder UI** — add, remove, and configure objects without restarting
- **OBJ import** with auto-normalization and optional smooth shading
- **BVH acceleration** for fast ray-scene intersection

## Primitives

`sphere`, `box`, `plane`, `rect`, `triangle`, `obj` (loaded from `.obj` files). Spheres with non-uniform scale automatically use an ellipsoid intersection.

## Materials

| Type | Notes |
|---|---|
| `lambertian` | Diffuse, cosine-weighted sampling |
| `metal` | Specular with fuzz parameter |
| `dielectric` | Refractive (IOR); skips direct light sampling |
| `emissive` | Area light source |

## Environments

`black`, `sky_default`, `sky_outdoor`, `sky_soft`, `sky_sunset` — HDR sky gradient with configurable sun direction and cone angle.

## Getting Started

**Prerequisites:** Go 1.21+, [Wails v2](https://wails.io/docs/gettingstarted/installation), and the Wails system dependencies for your platform (WebView2 on Windows).

```bash
# Install Wails CLI (if not already installed)
go install github.com/wailsapp/wails/v2/cmd/wails@latest

# Run in development mode (hot-reload)
wails dev

# Build a production binary
wails build
```

> **Windows note:** If you have a 32-bit Go at `C:\Program Files (x86)\Go`, it may shadow the 64-bit installation and cause crashes under concurrent workloads. Fix the PATH before running:
> ```bash
> export PATH="/c/Users/<you>/go/bin:/c/Program Files/Go/bin:$PATH" && export GOTOOLCHAIN=local
> ```

## Usage

1. Launch the app (`wails dev` or the built binary).
2. Use the **right sidebar** to add objects to the scene and configure their material, transform, and scale.
3. Use the **3D viewport** (right pane) to visually position objects — click to select, then drag the gizmo to translate/rotate/scale. The viewport camera syncs with the render camera inputs.
4. Use the **left sidebar** to set camera position, render resolution, samples per pixel, and ray depth.
5. Click **Render** — tiles will appear on the canvas as they complete.
6. Optionally apply a denoiser after rendering from the left sidebar.

### Viewport Controls

| Action | Input |
|---|---|
| Orbit | Left-drag |
| Pan / Zoom | Right-drag / Scroll |
| Select object | Click mesh |
| Translate / Rotate / Scale | `G` / `R` / `S` (or toolbar buttons) |
| Hold Ctrl while dragging | Snap (0.5 units / 15° / 0.25 scale) |
| Deselect | Escape |
| Delete selected | Delete / Backspace |
| Undo / Redo | Ctrl+Z / Ctrl+Shift+Z |

The render pane and viewport pane are separated by a draggable divider.

### Preset Scenes

Load a preset from the UI to quickly explore the renderer:

| Preset | Description |
|---|---|
| `cornell` | Classic Cornell box with glass and metal spheres |
| `cornell_suzanne` | Cornell box with the Suzanne OBJ mesh |
| `triangle_plane` | Outdoor scene with a ground plane, triangle, box, and sphere |

## Architecture

```
go-rays/
├── main.go / app.go       # Wails entry point; all bound Go methods; render lifecycle
├── scene_config.go        # Serializable scene types; buildObject / buildSceneFromObjects
├── core/                  # Hittable + Material interfaces, Ray, BVH, AABB
├── material/              # Lambertian, Metal, Dielectric, DiffuseLight
├── scene/                 # Sphere, Box, Rect, Plane, Triangle, Ellipsoid, OBJ loader, environments
├── render/                # Tile renderer, MIS integrator, G-buffer pass, denoisers, light sampling
├── vec3/ / color/         # Math primitives
└── frontend/              # Vanilla-JS UI (index.html, main.js, style.css)
```

Go methods are exposed to the frontend via auto-generated stubs in `frontend/wailsjs/`. The renderer emits `tile:complete` events with base64-encoded RGBA tile data; the JS canvas listener blits each tile as it arrives.
