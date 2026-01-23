package render

import (
	"gorays/core"
	"gorays/vec3"
	"math"
	"math/rand"
)

// RayColor computes the color seen along ray r in the scene (BVH root)
func RayColor(r core.Ray, world core.Hittable, depth int) Color {
	if depth <= 0 {
		// Exceeded recursion depth
		return vec3.New(0, 0, 0)
	}

	var rec core.HitRecord
	hitAnything := world.Hit(r, 0.001, math.Inf(1), &rec)

	if hitAnything && rec.Material != nil {
		atten, scattered, ok := rec.Material.Scatter(r, rec)
		if ok {
			return atten.Mul(RayColor(scattered, world, depth-1))
		}
		return vec3.New(0, 0, 0)
	}

	// Background gradient
	unitDir := r.Direction.Normalize()
	t := 0.5 * (unitDir.Y + 1.0)
	return vec3.New(1, 1, 1).
		MulScalar(1.0 - t).
		Add(vec3.New(0.5, 0.7, 1.0).MulScalar(t))
}

// RayColorRR computes color with Russian roulette termination
func RayColorRR(r core.Ray, world core.Hittable, depth int) Color {
	if depth <= 0 {
		return vec3.New(0, 0, 0)
	}

	var rec core.HitRecord
	hitAnything := world.Hit(r, 0.001, math.Inf(1), &rec)

	if !hitAnything || rec.Material == nil {
		unitDir := r.Direction.Normalize()
		t := 0.5 * (unitDir.Y + 1.0)
		return vec3.New(1, 1, 1).MulScalar(1 - t).Add(vec3.New(0.5, 0.7, 1.0).MulScalar(t))
	}

	atten, scattered, ok := rec.Material.Scatter(r, rec)
	if !ok {
		return vec3.New(0, 0, 0)
	}

	// Russian roulette probability based on max color component
	p := math.Max(atten.X, math.Max(atten.Y, atten.Z))
	if depth > 5 && rand.Float64() > p {
		return vec3.New(0, 0, 0)
	}

	// Recursive contribution scaled by probability
	return atten.Mul(RayColorRR(scattered, world, depth-1)).DivScalar(p)
}

// RandomInHemisphere returns a random unit vector in the hemisphere of a normal
func RandomInHemisphere(normal vec3.Vec3) vec3.Vec3 {
	inUnitSphere := vec3.RandomInUnitSphere()
	if inUnitSphere.Dot(normal) > 0.0 {
		return inUnitSphere
	}
	return inUnitSphere.MulScalar(-1)
}
