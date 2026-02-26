package main

import (
	"embed"
	"gorays/color"
	"gorays/core"
	"gorays/material"
	"gorays/scene"
	"gorays/vec3"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend
var assets embed.FS

func main() {
	app := NewApp()

	err := wails.Run(&options.App{
		Title:  "Go Path Tracer",
		Width:  1200,
		Height: 750,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		OnStartup: app.startup,
		Bind: []interface{}{
			app,
		},
	})
	if err != nil {
		panic(err)
	}
}

// CornellBoxScene objects and materials
func createCornellBox() ([]core.Hittable, map[string]core.Material) {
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
		scene.NewRect(
			vec3.New(200, 554, 0),
			vec3.New(130, 0, 0),
			vec3.New(0, 0, 105),
			light,
		),
		scene.NewRect(
			vec3.New(0, 0, -1000),
			vec3.New(555, 0, 0),
			vec3.New(0, 0, 1555),
			white,
		),
		scene.NewRect(
			vec3.New(0, 555, -1000),
			vec3.New(555, 0, 0),
			vec3.New(0, 0, 1555),
			white,
		),
		scene.NewRect(
			vec3.New(0, 0, -1000),
			vec3.New(0, 555, 0),
			vec3.New(0, 0, 1555),
			green,
		),
		scene.NewRect(
			vec3.New(555, 0, -1000),
			vec3.New(0, 555, 0),
			vec3.New(0, 0, 1555),
			red,
		),
		scene.NewRect(
			vec3.New(0, 0, 555),
			vec3.New(555, 0, 0),
			vec3.New(0, 555, 0),
			white,
		),
		scene.NewRect(
			vec3.New(0, 0, -1000),
			vec3.New(555, 0, 0),
			vec3.New(0, 555, 0),
			white,
		),
	}

	return objects, materials
}

// TrianglePlaneScene objects and materials
func createTrianglePlaneScene() ([]core.Hittable, map[string]core.Material) {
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

	objects := []core.Hittable{
		scene.NewPlane(
			vec3.New(0, 0, 0),
			vec3.New(0, 1, 0),
			ground,
		),
		scene.NewTriangle(
			vec3.New(-0.6, 0, 0.2),
			vec3.New(0.6, 0, 0.2),
			vec3.New(0, 1.2, 0.2),
			triangleMat,
		),
		scene.NewBox(
			vec3.New(-2.0, 0, -0.2),
			vec3.New(0.8, 0.8, 0.8),
			vec3.New(0, 0.35, 0),
			boxMat,
		),
		scene.NewSphere(
			vec3.New(1.7, 0.5, 0.2),
			0.5,
			sphereMat,
		),
	}

	return objects, materials
}
