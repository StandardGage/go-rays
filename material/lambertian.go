package material

import (
	"gorays/color"
	"gorays/core"
	"gorays/render"
	"gorays/vec3"
	"math"
	"math/rand"
)

type Lambertian struct {
	BaseMaterial
	Albedo color.Color
}

func NewLambertian(albedo color.Color) Lambertian {
	return Lambertian{
		BaseMaterial: BaseMaterial{},
		Albedo:       albedo,
	}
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

func (l Lambertian) IsDelta() bool {
	return false
}

func (l Lambertian) BRDF(
	rIn core.Ray,
	rec core.HitRecord,
	outDir vec3.Vec3,
) color.Color {
	return l.Albedo.DivScalar(math.Pi)
}

func (l Lambertian) PDF(
	rIn core.Ray,
	rec core.HitRecord,
	outDir vec3.Vec3,
) float64 {
	cosTheta := rec.Normal.Dot(outDir)
	if cosTheta <= 0 {
		return 0
	}
	return cosTheta / math.Pi
}
