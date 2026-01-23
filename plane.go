package main

import "math"

// Plane represents an infinite plane in 3D space
type Plane struct {
	Point    Vec3     // A point on the plane
	Normal   Vec3     // Normal vector of the plane (should be normalized)
	Material Material // Material of the plane
}

func (p Plane) Hit(r Ray, tMin, tMax float64, rec *HitRecord) bool {
	denom := p.Normal.Dot(r.Direction)
	if math.Abs(denom) < 1e-6 {
		return false
	}

	t := (p.Point.Sub(r.Origin)).Dot(p.Normal) / denom
	if t < tMin || t > tMax {
		return false
	}

	hitPoint := r.At(t)
	normal := p.Normal
	if denom > 0 {
		normal = normal.MulScalar(-1)
	}

	rec.T = t
	rec.Point = hitPoint
	rec.Normal = normal
	rec.Material = p.Material
	return true
}

// BoundingBox with value receiver
func (p Plane) BoundingBox() AABB {
	infinity := 1e6
	min := Vec3{-infinity, -0.0001, -infinity}
	max := Vec3{infinity, 0.0001, infinity}
	return AABB{Min: min, Max: max}
}
