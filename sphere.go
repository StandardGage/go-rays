package main

import "math"

type Sphere struct {
	Center   Vec3
	Radius   float64
	Material Material
}

func (s Sphere) Hit(r Ray, tMin, tMax float64, rec *HitRecord) bool {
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
	rec.Normal = rec.Point.Sub(s.Center).DivScalar(s.Radius)
	rec.Material = s.Material
	return true
}

func (s Sphere) BoundingBox() AABB {
	r := Vec3{s.Radius, s.Radius, s.Radius}
	return AABB{
		Min: s.Center.Sub(r),
		Max: s.Center.Add(r),
	}
}
