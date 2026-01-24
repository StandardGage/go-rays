package main

import (
	"gorays/core"
	"gorays/material"
	"gorays/render"
	"gorays/scene"
	"gorays/vec3"
	"os"
	"runtime"
)

func main() {

	imageWidth := 400
	imageHeight := 225
	aspectRatio := float64(imageWidth) / float64(imageHeight)
	camera := core.NewCamera(aspectRatio, 90)
	// Materials
	ground := material.Lambertian{Albedo: vec3.New(0.8, 0.8, 0.0)}
	center := material.Lambertian{Albedo: vec3.New(0.1, 0.2, 0.5)}
	// metal := material.Metal{Albedo: vec3.New(0.8, 0.6, 0.2), Fuzz: 0.1}
	// dielectric := material.Dielectric{RefIdx: 2}

	model, _ := render.LoadOBJModel("models/Car.obj", center)

	tris := model.Instance(vec3.New(0, 0, -1), vec3.New(0.3, 0.3, 0.3))

	// Scene (flat list)
	objects := []core.Hittable{
		scene.Plane{
			Point:    vec3.New(0, -0.5, 0),
			Normal:   vec3.New(0, 1, 0),
			Material: ground,
		},
		// scene.Sphere{
		// 	Center:   vec3.New(-1, 0, -1),
		// 	Radius:   0.5,
		// 	Material: dielectric,
		// },
		// scene.Sphere{
		// 	Center:   vec3.New(1, 0, -1),
		// 	Radius:   0.5,
		// 	Material: metal,
		// },
	}
	for _, tri := range tris {
		objects = append(objects, &tri)
	}

	// Build BVH
	world := core.NewBVH(objects)

	renderer := render.Renderer{
		Width:           imageWidth,
		Height:          imageHeight,
		SamplesPerPixel: 1000,
		MaxDepth:        50,
		TileSize:        16,
		NumWorkers:      runtime.NumCPU(),
	}

	pixels := renderer.Render(camera, world)

	render.WritePPM(os.Stdout, pixels, imageWidth, imageHeight)

}
