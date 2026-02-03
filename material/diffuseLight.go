package material

import (
	"gorays/color"
	"gorays/core"
	"math/rand"
)

type DiffuseLight struct {
	BaseMaterial
	EmitColor color.Color
}

func NewDiffuseLight(emitColor color.Color) DiffuseLight {
	return DiffuseLight{
		BaseMaterial: BaseMaterial{},
		EmitColor:    emitColor,
	}
}

func (DiffuseLight) IsEmissive() bool {
	return true
}

func (d DiffuseLight) Scatter(
	rIn core.Ray,
	rec core.HitRecord,
	rng *rand.Rand,
) (color.Color, core.Ray, bool) {
	return color.New(0, 0, 0), core.Ray{}, false
}

func (d DiffuseLight) Emission(rec core.HitRecord) color.Color {
	return d.EmitColor
}

func (d DiffuseLight) IsDelta() bool {
	return false
}
