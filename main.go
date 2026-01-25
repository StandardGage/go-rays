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
	aspectRatio := 1.0
	width := 220//1600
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
	dielectric := material.Dielectric{RefIdx: 1.5}
	metal := material.Metal{Albedo: color.New(0.8, 0.8, 0.9), Fuzz: 0.0}

	objects := []core.Hittable{
		scene.NewBox(
			vec3.New(350, 0, 350), // near green wall
			vec3.New(120, 300, 120),
			vec3.New(0, 15, 0),
			dielectric,
		),
		scene.Sphere{
			Center:   vec3.New(190, 420, 190),
			Radius:   90,
			Material: metal,
		},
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
		// Floor
		scene.Rect{
			Origin:   vec3.New(0, 0, -1000),
			Edge1:    vec3.New(555, 0, 0),
			Edge2:    vec3.New(0, 0, 1555), // z from -1000 → 555
			Material: white,
		},
		// Ceiling
		scene.Rect{
			Origin:   vec3.New(0, 555, -1000),
			Edge1:    vec3.New(555, 0, 0),
			Edge2:    vec3.New(0, 0, 1555),
			Material: white,
		},
		// Left wall
		scene.Rect{
			Origin:   vec3.New(0, 0, -1000),
			Edge1:    vec3.New(0, 555, 0),
			Edge2:    vec3.New(0, 0, 1555),
			Material: green,
		},
		// Right wall
		scene.Rect{
			Origin:   vec3.New(555, 0, -1000),
			Edge1:    vec3.New(0, 555, 0),
			Edge2:    vec3.New(0, 0, 1555),
			Material: red,
		},
		// Back wall (behind scene)
		scene.Rect{
			Origin:   vec3.New(0, 0, 555),
			Edge1:    vec3.New(555, 0, 0),
			Edge2:    vec3.New(0, 555, 0),
			Material: white,
		},
		// Front wall (behind camera)
		scene.Rect{
			Origin:   vec3.New(0, 0, -1000),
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
		MaxDepth:        10,
		TileSize:        64,
		NumWorkers:      runtime.NumCPU(),
	}

	pixels := renderer.Render(camera, scene)

	render.WritePPM(os.Stdout, pixels, width, height)
}
