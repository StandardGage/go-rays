package main

type HitRecord struct {
	T         float64
	Point     Vec3
	Normal    Vec3
	FrontFace bool
	Material  Material
}

func (h *HitRecord) SetFaceNormal(r Ray, outwardNormal Vec3) {
	h.FrontFace = r.Direction.Dot(outwardNormal) < 0
	if h.FrontFace {
		h.Normal = outwardNormal
	} else {
		h.Normal = outwardNormal.MulScalar(-1)
	}
}

type Hittable interface {
	Hit(r Ray, tMin, tMax float64, rec *HitRecord) bool
	BoundingBox() AABB
}
