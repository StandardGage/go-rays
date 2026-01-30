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
	width := 1600 //1600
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
		scene.NewSphere(
			vec3.New(190, 420, 190),
			90,
			metal,
		),
		scene.NewSphere(
			vec3.New(190, 90, 190),
			90,
			white,
		),
		scene.NewRect( // light
			vec3.New(200, 554, 0),
			vec3.New(130, 0, 0),
			vec3.New(0, 0, 105),
			light,
		),
		scene.NewRect( // floor
			vec3.New(0, 0, -1000),
			vec3.New(555, 0, 0),
			vec3.New(0, 0, 1555),
			white,
		),
		scene.NewRect( // ceiling
			vec3.New(0, 555, -1000),
			vec3.New(555, 0, 0),
			vec3.New(0, 0, 1555),
			white,
		),
		scene.NewRect( // left wall
			vec3.New(0, 0, -1000),
			vec3.New(0, 555, 0),
			vec3.New(0, 0, 1555),
			green,
		),
		scene.NewRect( // right wall
			vec3.New(555, 0, -1000),
			vec3.New(0, 555, 0),
			vec3.New(0, 0, 1555),
			red,
		),
		scene.NewRect( // back wall (behind scene)
			vec3.New(0, 0, 555),
			vec3.New(555, 0, 0),
			vec3.New(0, 555, 0),
			white,
		),
		scene.NewRect( // front wall (behind camera)
			vec3.New(0, 0, -1000),
			vec3.New(555, 0, 0),
			vec3.New(0, 555, 0),
			white,
		),
	}

	var lights []scene.Rect
	for _, obj := range objects {
		if r, ok := obj.(scene.Rect); ok {
			if r.Material.IsEmissive() {
				lights = append(lights, r)
			}
		}
	}

	world := core.NewWorld(objects)

	scene := scene.Scene{
		World:       world,
		Environment: scene.BlackEnvironment(),
		Lights:      lights,
	}

	renderer := render.Renderer{
		Width:           width,
		Height:          height,
		SamplesPerPixel: 5000,
		MaxDepth:        10,
		MaxLightDepth:   1,
		TileSize:        8,
		NumWorkers:      runtime.NumCPU(),
	}

	pixels := renderer.Render(camera, scene)

	render.WritePPM(os.Stdout, pixels, width, height)
}
