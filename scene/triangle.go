package scene

import (
	"gorays/core"
	"gorays/vec3"
	"math"
)

type Triangle struct {
	V0, V1, V2 vec3.Vec3
	Material   core.Material
}

func (t Triangle) Hit(r core.Ray, tMin, tMax float64, rec *core.HitRecord) bool {
	e1 := t.V1.Sub(t.V0)
	e2 := t.V2.Sub(t.V0)
	h := r.Direction.Cross(e2)
	a := e1.Dot(h)

	if math.Abs(a) < 1e-8 {
		return false // Ray is parallel to triangle
	}

	f := 1.0 / a
	s := r.Origin.Sub(t.V0)
	u := f * s.Dot(h)
	if u < 0.0 || u > 1.0 {
		return false
	}

	q := s.Cross(e1)
	v := f * r.Direction.Dot(q)
	if v < 0.0 || u+v > 1.0 {
		return false
	}

	// Compute t to find where the intersection point is on the ray
	root := f * e2.Dot(q)
	if root < tMin || root > tMax {
		return false
	}

	rec.T = root
	rec.Point = r.At(rec.T)
	outwardNormal := e1.Cross(e2).Normalize()
	rec.SetFaceNormal(r, outwardNormal)
	rec.Material = t.Material
	return true
}

func (t Triangle) BoundingBox() core.AABB {
	min := vec3.New(
		math.Min(t.V0.X, math.Min(t.V1.X, t.V2.X)),
		math.Min(t.V0.Y, math.Min(t.V1.Y, t.V2.Y)),
		math.Min(t.V0.Z, math.Min(t.V1.Z, t.V2.Z)),
	)
	max := vec3.New(
		math.Max(t.V0.X, math.Max(t.V1.X, t.V2.X)),
		math.Max(t.V0.Y, math.Max(t.V1.Y, t.V2.Y)),
		math.Max(t.V0.Z, math.Max(t.V1.Z, t.V2.Z)),
	)
	return core.AABB{
		Min: min,
		Max: max,
	}
}
