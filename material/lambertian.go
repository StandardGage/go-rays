package material

import (
	"gorays/core"
	"gorays/render"
)

type Lambertian struct {
	Albedo render.Color
}

func (l Lambertian) Scatter(
	rIn core.Ray,
	rec core.HitRecord,
) (render.Color, core.Ray, bool) {

	scatterDir := render.RandomInHemisphere(rec.Normal)

	// Catch degenerate direction
	if scatterDir.LengthSquared() < 1e-8 {
		scatterDir = rec.Normal
	}

	scattered := core.NewRay(rec.Point, scatterDir)
	return l.Albedo, scattered, true
}
