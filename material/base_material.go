package material

import (
	"gorays/color"
	"gorays/core"
	"gorays/vec3"
	"math/rand"
)

// base material that all materials inherit from
type BaseMaterial struct{}

func (BaseMaterial) Scatter(
	rIn core.Ray,
	rec core.HitRecord,
	rng *rand.Rand,
) (color.Color, core.Ray, bool) {
	return color.New(0, 0, 0), core.Ray{}, false
}

func (BaseMaterial) Emission(rec core.HitRecord) color.Color {
	return color.New(0, 0, 0)
}

func (BaseMaterial) IsEmissive() bool {
	return false
}

func (BaseMaterial) IsDelta() bool {
	return true
}

func (BaseMaterial) BRDF(
	rIn core.Ray,
	rec core.HitRecord,
	outDir vec3.Vec3,
) color.Color {
	return color.New(0, 0, 0)
}

func (BaseMaterial) PDF(
	rIn core.Ray,
	rec core.HitRecord,
	outDir vec3.Vec3,
) float64 {
	return 0
}
