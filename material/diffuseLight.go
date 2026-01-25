package material

import (
	"gorays/color"
	"gorays/core"
	"math/rand"
)

type DiffuseLight struct {
	EmitColor color.Color
}

func (d DiffuseLight) Scatter(
	rIn core.Ray,
	rec core.HitRecord,
	rng *rand.Rand,
) (color.Color, core.Ray, bool) {
	return color.New(0, 0, 0), core.Ray{}, false
}

func (d DiffuseLight) Emitted(rec core.HitRecord) color.Color {
	return d.EmitColor
}
