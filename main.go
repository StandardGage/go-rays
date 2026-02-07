package main

import (
	"gorays/color"
	"gorays/core"
	"gorays/material"
	"gorays/render"
	"gorays/scene"
	"gorays/vec3"
	"os"
)

func main() {
	// Setup
	width := 400
	aspectRatio := 1.0
	height := int(float64(width) / aspectRatio)

	// Renderer
	renderer := render.NewRenderer(width, height, 1028, 30, 2)

	// Choose which scene to render
	// Uncomment the scene you want to render:

	// CornellBoxScene(renderer, width, height, aspectRatio)
	TrianglePlaneScene(renderer, width, height, aspectRatio)
}

// CornellBoxScene creates and renders the Cornell box scene
func CornellBoxScene(renderer render.Renderer, width, height int, aspectRatio float64) {
	// Camera
	camera := core.NewCameraSimple(
		vec3.New(278, 278, -800), // lookFrom
		vec3.New(278, 278, 0),    // lookAt
		40,                       // vfov
		aspectRatio,
	)

	objects, _ := createCornellBox()

	sc := scene.NewScene(objects, scene.BlackEnvironment())

	// Render
	pixels := renderer.Render(camera, sc)
	render.WritePPM(os.Stdout, pixels, width, height)
}

// createCornellBox returns the objects and materials for a Cornell box scene
func createCornellBox() ([]core.Hittable, map[string]core.Material) {
	// Materials
	red := material.NewLambertian(color.New(0.65, 0.05, 0.05))
	white := material.NewLambertian(color.New(0.73, 0.73, 0.73))
	green := material.NewLambertian(color.New(0.12, 0.45, 0.15))
	light := material.NewDiffuseLight(color.New(40, 40, 40))
	dielectric := material.NewDielectric(1.5)
	metal := material.NewMetal(color.New(0.8, 0.8, 0.9), 0.0)

	materials := map[string]core.Material{
		"red":        red,
		"white":      white,
		"green":      green,
		"light":      light,
		"dielectric": dielectric,
		"metal":      metal,
	}

	// Objects
	objects := []core.Hittable{
		scene.NewBox(
			vec3.New(350, 0, 350),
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
		scene.NewRect( // back wall
			vec3.New(0, 0, 555),
			vec3.New(555, 0, 0),
			vec3.New(0, 555, 0),
			white,
		),
		scene.NewRect( // front wall
			vec3.New(0, 0, -1000),
			vec3.New(555, 0, 0),
			vec3.New(0, 555, 0),
			white,
		),
	}

	return objects, materials
}

// TrianglePlaneScene creates and renders a scene with a plane and a triangle standing upright
func TrianglePlaneScene(renderer render.Renderer, width, height int, aspectRatio float64) {
	// Camera pulled back so the triangle doesn't dominate the frame,
	// and angled to include plane + sky (and the sun disc).
	camera := core.NewCameraSimple(
		vec3.New(-3, 1.2, -6), // lookFrom
		vec3.New(0, 0.9, 0),   // lookAt (near triangle center)
		55,                    // vfov
		aspectRatio,
	)

	objects, _ := createTrianglePlaneScene()

	// Use preset outdoor day lighting (optimized for clear shadows)
	// Other options: scene.SoftDayOptions(), scene.SunsetOptions()
	sky := scene.OutdoorDayOptions()

	// Optional: customize sun direction to be visible in frame
	sky.SunDirection = vec3.New(0.20, 0.30, 0.93).Normalize()

	sc := scene.NewScene(objects, scene.NewSkyEnvironment(sky))

	// Render
	pixels := renderer.Render(camera, sc)
	render.WritePPM(os.Stdout, pixels, width, height)
}

// createTrianglePlaneScene returns objects for a scene with a plane and an upright triangle
func createTrianglePlaneScene() ([]core.Hittable, map[string]core.Material) {
	// Materials
	ground := material.NewLambertian(color.New(0.3, 0.7, 0.3))
	triangleMat := material.NewLambertian(color.New(0.2, 0.6, 0.9))
	boxMat := material.NewLambertian(color.New(0.85, 0.35, 0.25))
	sphereMat := material.NewMetal(color.New(0.9, 0.9, 0.95), 0.05)

	materials := map[string]core.Material{
		"ground":   ground,
		"triangle": triangleMat,
		"box":      boxMat,
		"sphere":   sphereMat,
	}

	// Objects
	objects := []core.Hittable{
		// Ground plane (horizontal plane at y=0)
		scene.NewPlane(
			vec3.New(0, 0, 0), // point on plane
			vec3.New(0, 1, 0), // normal pointing up
			ground,
		),
		// Triangle standing upright on the plane
		// Triangle vertices: base points on the ground, apex pointing up
		scene.NewTriangle(
			vec3.New(-0.6, 0, 0.2), // v0 - left base point
			vec3.New(0.6, 0, 0.2),  // v1 - right base point
			vec3.New(0, 1.2, 0.2),  // v2 - apex point (standing upright)
			triangleMat,
		),
		// Cube to the left
		scene.NewBox(
			vec3.New(-2.0, 0, -0.2), // origin (min corner)
			vec3.New(0.8, 0.8, 0.8), // size
			vec3.New(0, 0.35, 0),    // rotation (radians)
			boxMat,
		),
		// Sphere to the right
		scene.NewSphere(
			vec3.New(1.7, 0.5, 0.2), // center
			0.5,                     // radius
			sphereMat,
		),
	}

	return objects, materials
}
