package main

import (
	"gorays/color"
	"gorays/core"
	"gorays/material"
	"gorays/render"
	"gorays/scene"
	"gorays/vec3"
	"os"
	"runtime"
)

func main() {
	aspectRatio := 16.0 / 9.0
	width := 220
	height := int(float64(width) / aspectRatio)
	camera := core.NewCamera(
		vec3.New(278, 278, -800),
		vec3.New(278, 278, 0),
		vec3.New(0, 1, 0),
		40,
		aspectRatio,
	)
	// Materials
	red := material.Lambertian{Albedo: color.New(0.65, 0.05, 0.05)}
	white := material.Lambertian{Albedo: color.New(0.73, 0.73, 0.73)}
	green := material.Lambertian{Albedo: color.New(0.12, 0.45, 0.15)}
	light := material.DiffuseLight{EmitColor: color.New(10, 10, 10)}

	objects := []core.Hittable{
		scene.NewBox(
			vec3.New(350, 0, 350), // near green wall
			vec3.New(120, 300, 120),
			white,
		),

		scene.Sphere{
			Center:   vec3.New(190, 90, 190),
			Radius:   90,
			Material: white,
		},
		scene.Rect{ // light
			Origin:   vec3.New(200, 554, 0),
			Edge1:    vec3.New(130, 0, 0),
			Edge2:    vec3.New(0, 0, 105),
			Material: light,
		},
		scene.Rect{ // cieling (white)
			Origin:   vec3.New(0, 555, 0),
			Edge1:    vec3.New(555, 0, 0),
			Edge2:    vec3.New(0, 0, 555),
			Material: white,
		},
		scene.Rect{ // floor (white)
			Origin:   vec3.New(0, 0, 0),
			Edge1:    vec3.New(555, 0, 0),
			Edge2:    vec3.New(0, 0, 555),
			Material: white,
		},
		scene.Rect{ // left wall (green)
			Origin:   vec3.New(0, 0, 0),
			Edge1:    vec3.New(0, 0, 555),
			Edge2:    vec3.New(0, 555, 0),
			Material: green,
		},
		scene.Rect{ // right wall (red)
			Origin:   vec3.New(555, 0, 0),
			Edge1:    vec3.New(0, 0, 555),
			Edge2:    vec3.New(0, 555, 0),
			Material: red,
		},
		scene.Rect{ // back wall (white)
			Origin:   vec3.New(0, 0, 555),
			Edge1:    vec3.New(555, 0, 0),
			Edge2:    vec3.New(0, 555, 0),
			Material: white,
		},
	}

	world := core.NewWorld(objects)

	scene := scene.Scene{
		World:       world,
		Environment: scene.BlackEnvironment(),
	}

	renderer := render.Renderer{
		Width:           width,
		Height:          height,
		SamplesPerPixel: 1000,
		MaxDepth:        3,
		TileSize:        16,
		NumWorkers:      runtime.NumCPU(),
	}

	pixels := renderer.Render(camera, scene)

	render.WritePPM(os.Stdout, pixels, width, height)
}
