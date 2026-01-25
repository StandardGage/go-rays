package render

import (
	"gorays/color"
	"gorays/core"
	"gorays/scene"
	"gorays/vec3"
	"math"
	"math/rand"
)

func SampleRectLight(
	rec core.HitRecord,
	light scene.Rect,
	world core.Hittable,
	rng *rand.Rand,
) (dir vec3.Vec3, pdf float64, Le color.Color, ok bool) {

	u := rng.Float64()
	v := rng.Float64()

	lightPoint := light.Origin.
		Add(light.Edge1.MulScalar(u)).
		Add(light.Edge2.MulScalar(v))

	toLight := lightPoint.Sub(rec.Point)
	distSq := toLight.LengthSquared()
	dist := toLight.Length()
	dir = toLight.DivScalar(dist) // from shading point to light

	// remove cosSurface early exit
	// let integrator multiply by cosTheta

	cosLight := light.Normal.Dot(dir.MulScalar(-1))
	if cosLight <= 0 {
		return
	}

	// visibility test
	shadowRay := core.NewRay(
		rec.Point.Add(rec.Normal.MulScalar(1e-4)),
		dir,
	)

	var tmp core.HitRecord
	if world.Hit(shadowRay, 0.001, dist-1e-4, &tmp) {
		return
	}

	area := math.Sqrt(light.Edge1LenSq * light.Edge2LenSq)
	pdf = distSq / (area * cosLight)

	Le = light.Material.Emission(rec)
	ok = true
	return
}
