package render

import (
	"gorays/color"
	"gorays/core"
	"gorays/scene"
	"gorays/vec3"
	"math"
	"math/rand"
)

// SampleRectLightSolidAngle samples a rectangular area light
// and returns a SOLID-ANGLE pdf (sr^-1)
func SampleRectLightSolidAngle(
	rec core.HitRecord,
	light scene.Rect,
	world core.Hittable,
	rng *rand.Rand,
) (wi vec3.Vec3, pdf float64, Le color.Color, ok bool) {

	// Uniformly sample the rectangle by area
	u := rng.Float64()
	v := rng.Float64()

	lightPoint := light.Origin.
		Add(light.Edge1.MulScalar(u)).
		Add(light.Edge2.MulScalar(v))

	toLight := lightPoint.Sub(rec.Point)
	distSq := toLight.LengthSquared()
	dist := math.Sqrt(distSq)
	wi = toLight.DivScalar(dist)

	// Cosine at the light (IMPORTANT)
	cosLight := light.Normal.Dot(wi.MulScalar(-1))
	if cosLight <= 0 {
		return
	}

	// Shadow ray (visibility test)
	// Use consistent epsilon and check slightly before the light
	epsilon := 1e-4
	shadowRay := core.NewRay(
		rec.Point.Add(rec.Normal.MulScalar(epsilon)),
		wi,
	)

	var tmp core.HitRecord
	// Check up to distance minus epsilon to avoid hitting the light itself
	if world.Hit(shadowRay, epsilon, dist-epsilon, &tmp) {
		return
	}

	// Area of the rectangle
	area := math.Sqrt(light.Edge1LenSq * light.Edge2LenSq)

	// Convert area pdf -> solid angle pdf
	// pdf = distance^2 / (area * cos_light)
	pdf = distSq / (area * cosLight)

	Le = light.Material.Emission(core.HitRecord{Point: lightPoint, Normal: light.Normal})
	ok = true
	return
}

// RectLightPDFSolidAngle computes the SOLID-ANGLE pdf
// for a ray that hit a rectangular light
func RectLightPDFSolidAngle(
	shadingRec core.HitRecord,
	lightRec core.HitRecord,
	l any,
) float64 {
	light := l.(scene.Rect)

	toLight := lightRec.Point.Sub(shadingRec.Point)
	distSq := toLight.LengthSquared()
	dist := math.Sqrt(distSq)
	wi := toLight.DivScalar(dist)

	cosLight := light.Normal.Dot(wi.MulScalar(-1))
	if cosLight <= 0 {
		return 0
	}

	area := math.Sqrt(light.Edge1LenSq * light.Edge2LenSq)

	return distSq / (area * cosLight)
}