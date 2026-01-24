package scene

import (
	"gorays/core"
	"gorays/vec3"
	"math"
)

type Rect struct {
	Origin   vec3.Vec3 // corner point
	Edge1    vec3.Vec3 // edge vector along one side
	Edge2    vec3.Vec3 // edge vector along other side
	Material core.Material
}

func (r Rect) Hit(ray core.Ray, tMin, tMax float64, rec *core.HitRecord) bool {
	normal := r.Edge1.Cross(r.Edge2).Normalize()

	denom := ray.Direction.Dot(normal)
	if math.Abs(denom) < 1e-8 {
		return false // ray parallel to rectangle
	}

	t := (r.Origin.Sub(ray.Origin)).Dot(normal) / denom
	if t < tMin || t > tMax {
		return false
	}

	p := ray.At(t)
	local := p.Sub(r.Origin)

	// project point onto the edges
	u := local.Dot(r.Edge1) / r.Edge1.Dot(r.Edge1)
	v := local.Dot(r.Edge2) / r.Edge2.Dot(r.Edge2)

	if u < 0 || u > 1 || v < 0 || v > 1 {
		return false
	}

	rec.T = t
	rec.Point = p
	rec.SetFaceNormal(ray, normal)
	rec.Material = r.Material
	return true
}

func (r Rect) BoundingBox() core.AABB {
	epsilon := 0.0001
	return core.AABB{
		Min: vec3.New(
			min(r.Origin.X, r.Origin.X+r.Edge1.X, r.Origin.X+r.Edge2.X)-epsilon,
			min(r.Origin.Y, r.Origin.Y+r.Edge1.Y, r.Origin.Y+r.Edge2.Y)-epsilon,
			min(r.Origin.Z, r.Origin.Z+r.Edge1.Z, r.Origin.Z+r.Edge2.Z)-epsilon,
		),
		Max: vec3.New(
			max(r.Origin.X, r.Origin.X+r.Edge1.X, r.Origin.X+r.Edge2.X)+epsilon,
			max(r.Origin.Y, r.Origin.Y+r.Edge1.Y, r.Origin.Y+r.Edge2.Y)+epsilon,
			max(r.Origin.Z, r.Origin.Z+r.Edge1.Z, r.Origin.Z+r.Edge2.Z)+epsilon,
		),
	}
}
