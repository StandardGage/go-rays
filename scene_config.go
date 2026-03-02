package main

import (
	"fmt"
	"gorays/color"
	"gorays/core"
	"gorays/material"
	"gorays/scene"
	"gorays/vec3"
	"math"
)

// MaterialConfig holds serializable material parameters.
type MaterialConfig struct {
	Type      string     `json:"type"`      // "lambertian" | "metal" | "dielectric" | "emissive"
	Color     [3]float64 `json:"color"`     // RGB in [0,1]
	Fuzz      float64    `json:"fuzz"`      // metal fuzziness [0,1]
	RefIdx    float64    `json:"refIdx"`    // dielectric index of refraction
	Intensity float64    `json:"intensity"` // emissive multiplier
}

// SceneObjectDef holds all parameters for a scene object, serializable for Wails.
type SceneObjectDef struct {
	ID       string         `json:"id"`
	Type     string         `json:"type"`     // "sphere" | "box" | "plane" | "rect" | "triangle" | "obj"
	Name     string         `json:"name"`
	Position [3]float64     `json:"position"` // world position
	Rotation [3]float64     `json:"rotation"` // Euler angles in degrees → radians internally
	Scale    [3]float64     `json:"scale"` // per-axis scale multiplier [X, Y, Z]
	Radius   float64        `json:"radius"`   // sphere
	Size     [3]float64     `json:"size"`     // box: x/y/z; rect: width(X)=Size[0], height(Z)=Size[2]
	Vertices      [3][3]float64 `json:"vertices"`      // triangle: world-space v0, v1, v2
	SmoothShading bool          `json:"smoothShading"` // OBJ only: interpolate vertex normals
	Material      MaterialConfig `json:"material"`
}

// CameraConfig holds camera parameters for a render.
type CameraConfig struct {
	From [3]float64 `json:"from"`
	At   [3]float64 `json:"at"`
	FOV  float64    `json:"fov"`
}

func deg2rad(d float64) float64 { return d * math.Pi / 180.0 }

func buildMaterial(cfg MaterialConfig) core.Material {
	c := color.New(cfg.Color[0], cfg.Color[1], cfg.Color[2])
	switch cfg.Type {
	case "metal":
		return material.NewMetal(c, cfg.Fuzz)
	case "dielectric":
		ior := cfg.RefIdx
		if ior <= 0 {
			ior = 1.5
		}
		return material.NewDielectric(ior)
	case "emissive":
		intensity := cfg.Intensity
		if intensity <= 0 {
			intensity = 5.0
		}
		emit := color.New(cfg.Color[0]*intensity, cfg.Color[1]*intensity, cfg.Color[2]*intensity)
		return material.NewDiffuseLight(emit)
	default: // "lambertian"
		return material.NewLambertian(c)
	}
}

func buildObject(def SceneObjectDef, objContents map[string]string) ([]core.Hittable, error) {
	mat := buildMaterial(def.Material)
	pos := vec3.New(def.Position[0], def.Position[1], def.Position[2])
	rotRad := vec3.New(deg2rad(def.Rotation[0]), deg2rad(def.Rotation[1]), deg2rad(def.Rotation[2]))

	// Per-axis scale; default each zero axis to 1.
	sx, sy, sz := def.Scale[0], def.Scale[1], def.Scale[2]
	if sx == 0 {
		sx = 1.0
	}
	if sy == 0 {
		sy = 1.0
	}
	if sz == 0 {
		sz = 1.0
	}

	switch def.Type {
	case "sphere":
		r := def.Radius
		if r <= 0 {
			r = 0.5
		}
		// Uniform scale → fast Sphere; any per-axis stretch → Ellipsoid.
		if sx == sy && sy == sz {
			return []core.Hittable{scene.NewSphere(pos, r*sx, mat)}, nil
		}
		return []core.Hittable{scene.NewEllipsoid(pos, vec3.New(r*sx, r*sy, r*sz), mat)}, nil

	case "box":
		size := vec3.New(def.Size[0]*sx, def.Size[1]*sy, def.Size[2]*sz)
		if size.X <= 0 {
			size.X = 1
		}
		if size.Y <= 0 {
			size.Y = 1
		}
		if size.Z <= 0 {
			size.Z = 1
		}
		return []core.Hittable{scene.NewBox(pos, size, rotRad, mat)}, nil

	case "plane":
		normal := vec3.New(0, 1, 0).Rotate(rotRad).Normalize()
		return []core.Hittable{scene.NewPlane(pos, normal, mat)}, nil

	case "rect":
		w := def.Size[0] * sx
		h := def.Size[2] * sz // Size[2] = height along Z axis
		if w <= 0 {
			w = 1
		}
		if h <= 0 {
			h = 1
		}
		// Default edges along X and Z, rotated by object rotation.
		edge1 := vec3.New(w, 0, 0).Rotate(rotRad)
		edge2 := vec3.New(0, 0, h).Rotate(rotRad)
		return []core.Hittable{scene.NewRect(pos, edge1, edge2, mat)}, nil

	case "triangle":
		v0 := vec3.New(def.Vertices[0][0], def.Vertices[0][1], def.Vertices[0][2])
		v1 := vec3.New(def.Vertices[1][0], def.Vertices[1][1], def.Vertices[1][2])
		v2 := vec3.New(def.Vertices[2][0], def.Vertices[2][1], def.Vertices[2][2])
		return []core.Hittable{scene.NewTriangle(v0, v1, v2, mat)}, nil

	case "obj":
		content, ok := objContents[def.ID]
		if !ok {
			return nil, fmt.Errorf("OBJ content not found for object %s", def.ID)
		}
		return scene.LoadOBJ(content, pos, rotRad, vec3.New(sx, sy, sz), mat, def.SmoothShading)

	default:
		return nil, fmt.Errorf("unknown object type: %s", def.Type)
	}
}

func buildSceneFromObjects(objects []SceneObjectDef, contents map[string]string, env string) (scene.Scene, error) {
	if len(objects) == 0 {
		return scene.Scene{}, fmt.Errorf("scene is empty — add at least one object before rendering")
	}

	var all []core.Hittable
	for _, def := range objects {
		hittables, err := buildObject(def, contents)
		if err != nil {
			return scene.Scene{}, fmt.Errorf("object %q: %w", def.Name, err)
		}
		all = append(all, hittables...)
	}

	var environment scene.Environment
	switch env {
	case "black":
		environment = scene.BlackEnvironment()
	case "sky_outdoor":
		environment = scene.NewSkyEnvironment(scene.OutdoorDayOptions())
	case "sky_soft":
		environment = scene.NewSkyEnvironment(scene.SoftDayOptions())
	case "sky_sunset":
		environment = scene.NewSkyEnvironment(scene.SunsetOptions())
	default: // "sky_default"
		environment = scene.NewSkyEnvironment(scene.DefaultSkyOptions())
	}

	return scene.NewScene(all, environment), nil
}
