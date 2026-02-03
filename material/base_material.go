package material

import (
	"gorays/color"
	"gorays/core"
	"gorays/vec3"
)

// base material that all materials inherit from
type BaseMaterial struct {
	core.Material
}

func (BaseMaterial) Emission(rec core.HitRecord) color.Color {
	return color.New(0, 0, 0)
}

func (BaseMaterial) Scatter() {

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
