package main

type Metal struct {
	Albedo Vec3
	Fuzz   float64 // how blurry the reflection is
}

func (m Metal) Scatter(
	rIn Ray,
	rec HitRecord,
) (Color, Ray, bool) {

	reflected := Reflect(rIn.Direction.Normalize(), rec.Normal)
	fuzzed := reflected.Add(RandomInUnitSphere().MulScalar(m.Fuzz))

	scattered := NewRay(rec.Point, fuzzed)
	ok := scattered.Direction.Dot(rec.Normal) > 0

	return m.Albedo, scattered, ok
}
