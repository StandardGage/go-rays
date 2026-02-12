package material

import (
	"gorays/color"
	"gorays/core"
	"gorays/vec3"
	"math/rand"
)

type Metal struct {
	BaseMaterial
	Albedo color.Color
	Fuzz   float64 // how blurry the reflection is
}

func NewMetal(albedo color.Color, fuzz float64) Metal {
	return Metal{
		BaseMaterial: BaseMaterial{},
		Albedo:       albedo,
		Fuzz:         fuzz,
	}
}

func (m Metal) Scatter(
	rIn core.Ray,
	rec core.HitRecord,
	rng *rand.Rand,
) (color.Color, core.Ray, bool) {

	reflected := vec3.Reflect(rIn.Direction.Normalize(), rec.Normal)
	fuzzed := reflected.Add(vec3.RandomInUnitSphere(rng).MulScalar(m.Fuzz))

	scattered := core.NewRay(rec.Point, fuzzed)
	ok := scattered.Direction.Dot(rec.Normal) > 0

	return m.Albedo, scattered, ok
}
