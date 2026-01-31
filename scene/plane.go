package scene

import (
	"gorays/core"
	"gorays/vec3"
	"math"
)

// Plane represents an infinite plane in 3D space
type Plane struct {
	Point    vec3.Vec3     // A point on the plane
	Normal   vec3.Vec3     // Normal vector of the plane (should be normalized)
	Material core.Material // Material of the plane
	BBox     core.AABB     // Bounding box of the plane
}

func NewPlane(point, normal vec3.Vec3, material core.Material) *Plane {
	infinity := 1e6
	min := vec3.New(-infinity, -infinity, -infinity)
	max := vec3.New(infinity, infinity, infinity)
	return &Plane{
		Point:    point,
		Normal:   normal.Normalize(),
		Material: material,
		BBox:     core.AABB{Min: min, Max: max},
	}
}

func (p Plane) Hit(r core.Ray, tMin, tMax float64, rec *core.HitRecord) bool {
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
	rec.Object = p
	return true
}

// BoundingBox with value receiver
func (p Plane) BoundingBox() core.AABB {
	return p.BBox
}
