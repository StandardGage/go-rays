package main

import "math"

type Plane struct {
	Point    Vec3 // any point on the plane
	Normal   Vec3 // must be normalized
	Material Material
}

func (p Plane) Hit(r Ray, tMin, tMax float64) (HitRecord, bool) {
	denom := p.Normal.Dot(r.Direction)
	if math.Abs(denom) < 1e-8 {
		return HitRecord{}, false // parallel
	}

	t := p.Point.Sub(r.Origin).Dot(p.Normal) / denom
	if t < tMin || t > tMax {
		return HitRecord{}, false
	}

	rec := HitRecord{}
	rec.T = t
	rec.Point = r.At(rec.T)
	rec.SetFaceNormal(r, p.Normal)
	rec.Material = p.Material

	return rec, true
}