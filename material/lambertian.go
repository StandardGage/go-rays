package material

import (
	"gorays/color"
	"gorays/core"
	"gorays/render"
)

type Lambertian struct {
	Albedo color.Color
}

func (l Lambertian) Scatter(
	rIn core.Ray,
	rec core.HitRecord,
) (color.Color, core.Ray, bool) {

	scatterDir := render.RandomInHemisphere(rec.Normal)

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
