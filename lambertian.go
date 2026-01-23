package main

type Lambertian struct {
	Albedo Color
}

func (l Lambertian) Scatter(
	rIn Ray,
	rec HitRecord,
) (Color, Ray, bool) {

	scatterDir := RandomInHemisphere(rec.Normal)

	// Catch degenerate direction
	if scatterDir.LengthSquared() < 1e-8 {
		scatterDir = rec.Normal
	}

	scattered := NewRay(rec.Point, scatterDir)
	return l.Albedo, scattered, true
}
