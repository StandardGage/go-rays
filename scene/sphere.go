package scene

import (
	"gorays/core"
	"gorays/vec3"
	"math"
)

type Sphere struct {
	Center   vec3.Vec3
	Radius   float64
	Material core.Material
}

func (s Sphere) Hit(r core.Ray, tMin, tMax float64, rec *core.HitRecord) bool {
	oc := r.Origin.Sub(s.Center)
	a := r.Direction.Dot(r.Direction)
	half_b := oc.Dot(r.Direction)
	c := oc.Dot(oc) - s.Radius*s.Radius
	discriminant := half_b*half_b - a*c

	if discriminant < 0 {
		return false
	}

	sqrtd := math.Sqrt(discriminant)
	root := (-half_b - sqrtd) / a
	if root < tMin || root > tMax {
		root = (-half_b + sqrtd) / a
		if root < tMin || root > tMax {
			return false
		}
	}

	rec.T = root
	rec.Point = r.At(rec.T)
	outwardNormal := rec.Point.Sub(s.Center).DivScalar(s.Radius)
	rec.SetFaceNormal(r, outwardNormal)
	rec.Material = s.Material
	return true
}

func (s Sphere) BoundingBox() core.AABB {
	r := vec3.New(s.Radius, s.Radius, s.Radius)
	return core.AABB{
		Min: s.Center.Sub(r),
		Max: s.Center.Add(r),
	}
}
