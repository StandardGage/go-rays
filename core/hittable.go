package core

import (
	"gorays/vec3"
)

type HitRecord struct {
	T         float64
	Point     vec3.Vec3
	Normal    vec3.Vec3
	FrontFace bool
	Material  Material
	Object    Hittable
}

func (h *HitRecord) SetFaceNormal(r Ray, outwardNormal vec3.Vec3) {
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
