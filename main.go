package main

import (
	"os"
	"runtime"
)

func main() {

	imageWidth := 400
	imageHeight := 225
	camera := NewCamera(16.0 / 9.0)
	// Materials
	ground := Lambertian{Albedo: NewVec3(0.1, 0.8, 0.0)}
	center := Lambertian{Albedo: NewVec3(0.1, 0.2, 0.5)}
	metal := Metal{Albedo: NewVec3(0.8, 0.6, 0.2), Fuzz: 0.1}

	// Scene (flat list)
	objects := []Hittable{
		Plane{
			Point:    NewVec3(0, -0.5, 0),
			Normal:   NewVec3(0, 1, 0),
			Material: ground,
		},
		Sphere{
			Center:   NewVec3(0, 0, -1),
			Radius:   0.5,
			Material: center,
		},
		Sphere{
			Center:   NewVec3(1, 0, -1),
			Radius:   0.5,
			Material: metal,
		},
	}

	// Build BVH
	world := NewBVH(objects)

	renderer := Renderer{
		Width:           imageWidth,
		Height:          imageHeight,
		SamplesPerPixel: 100,
		MaxDepth:        50,
		TileSize:        16,
		NumWorkers:      runtime.NumCPU(),
	}

	pixels := renderer.Render(camera, world)

	WritePPM(os.Stdout, pixels, imageWidth, imageHeight)

}
