package render

import (
	"gorays/color"
	"gorays/core"
	"gorays/scene"
	"gorays/vec3"

	"math"
	"math/rand"
)

// RayColor computes the color seen along ray r in the scene (BVH root)
func RayColor(r core.Ray, scene scene.Scene, depth int) color.Color {
	if depth <= 0 {
		return color.New(0, 0, 0)
	}

	var rec core.HitRecord
	if !scene.World.Hit(r, 0.001, math.Inf(1), &rec) {
		// background (you may want pure black for Cornell box)
		return scene.Environment.EmitColor(r)
	}

	// Safe: we only reach here if we hit something
	emitted := rec.Material.Emitted(rec)

	atten, scattered, ok := rec.Material.Scatter(r, rec)
	if !ok {
		// Light source: no scattering
		return emitted
	}

	return emitted.Add(
		atten.Mul(RayColor(scattered, scene, depth-1)),
	)
}

// RayColorRR computes color with Russian roulette termination
func RayColorRR(r core.Ray, scene scene.Scene, depth int) color.Color {
	if depth <= 0 {
		return color.New(0, 0, 0)
	}

	var rec core.HitRecord
	if !scene.World.Hit(r, 0.001, math.Inf(1), &rec) {
		return scene.Environment.EmitColor(r)
	}

	emitted := rec.Material.Emitted(rec)

	atten, scattered, ok := rec.Material.Scatter(r, rec)
	if !ok {
		return emitted
	}

	p := math.Max(atten.X, math.Max(atten.Y, atten.Z))
	if depth > 5 && rand.Float64() > p {
		return emitted
	}

	return emitted.Add(
		atten.
			Mul(RayColorRR(scattered, scene, depth-1)).
			DivScalar(p),
	)
}

// RandomInHemisphere returns a random unit vector in the hemisphere of a normal
func RandomInHemisphere(normal vec3.Vec3) vec3.Vec3 {
	inUnitSphere := vec3.RandomInUnitSphere()
	if inUnitSphere.Dot(normal) > 0.0 {
		return inUnitSphere
	}
	return inUnitSphere.MulScalar(-1)
}
