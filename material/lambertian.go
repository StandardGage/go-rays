package material

import (
	"gorays/color"
	"gorays/core"
	"gorays/render"
	"math/rand"
)

type Lambertian struct {
	Albedo color.Color
}

func (l Lambertian) Scatter(
	rIn core.Ray,
	rec core.HitRecord,
	rng *rand.Rand,
) (color.Color, core.Ray, bool) {

	scatterDir := render.RandomCosineHemisphere(rec.Normal, rng)

	// Catch degenerate direction
	if scatterDir.LengthSquared() < 1e-8 {
		scatterDir = rec.Normal
	}

	scattered := core.NewRay(rec.Point, scatterDir)
	return l.Albedo, scattered, true
}

func (l Lambertian) Emitted(rec core.HitRecord) color.Color {
	return color.New(0, 0, 0)
}
