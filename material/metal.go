package material

import (
	"gorays/color"
	"gorays/core"
	"gorays/vec3"
	"math/rand"
)

type Metal struct {
	Albedo color.Color
	Fuzz   float64 // how blurry the reflection is
}

func (m Metal) Scatter(
	rIn core.Ray,
	rec core.HitRecord,
	rng *rand.Rand,
) (color.Color, core.Ray, bool) {

	reflected := vec3.Reflect(rIn.Direction.Normalize(), rec.Normal)
	fuzzed := reflected.Add(vec3.RandomInUnitSphere().MulScalar(m.Fuzz))

	scattered := core.NewRay(rec.Point, fuzzed)
	ok := scattered.Direction.Dot(rec.Normal) > 0

	return m.Albedo, scattered, ok
}

func (m Metal) Emitted(rec core.HitRecord) color.Color {
	return color.New(0, 0, 0)
}
