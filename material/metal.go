package material

import (
	"gorays/core"
	"gorays/render"
	"gorays/vec3"
)

type Metal struct {
	Albedo render.Color
	Fuzz   float64 // how blurry the reflection is
}

func (m Metal) Scatter(
	rIn core.Ray,
	rec core.HitRecord,
) (render.Color, core.Ray, bool) {

	reflected := vec3.Reflect(rIn.Direction.Normalize(), rec.Normal)
	fuzzed := reflected.Add(vec3.RandomInUnitSphere().MulScalar(m.Fuzz))

	scattered := core.NewRay(rec.Point, fuzzed)
	ok := scattered.Direction.Dot(rec.Normal) > 0

	return m.Albedo, scattered, ok
}
