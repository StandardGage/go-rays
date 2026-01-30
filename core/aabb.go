package core

import (
	"gorays/vec3"
	"math"
)

// Axis-Aligned Bounding Box
type AABB struct {
	Min vec3.Vec3
	Max vec3.Vec3
}

func SurroundingBox(box0, box1 AABB) AABB {
	small := vec3.Vec3{
		X: min(box0.Min.X, box1.Min.X),
		Y: min(box0.Min.Y, box1.Min.Y),
		Z: min(box0.Min.Z, box1.Min.Z),
	}
	big := vec3.Vec3{
		X: max(box0.Max.X, box1.Max.X),
		Y: max(box0.Max.Y, box1.Max.Y),
		Z: max(box0.Max.Z, box1.Max.Z),
	}
	return AABB{Min: small, Max: big}
}

func (box AABB) Hit(r Ray, tMin, tMax float64) bool {
	for axis := 0; axis < 3; axis++ {
		invD := 1.0 / r.Direction.Axis(axis)

		t0 := (box.Min.Axis(axis) - r.Origin.Axis(axis)) * invD
		t1 := (box.Max.Axis(axis) - r.Origin.Axis(axis)) * invD

		if invD < 0 {
			t0, t1 = t1, t0
		}

		if t0 > tMin {
			tMin = t0
		}

		if t1 < tMax {
			tMax = t1
		}

		if tMax <= tMin {
			return false
		}
	}
	return true
}

func (a AABB) Union(b AABB) AABB {
	return AABB{
		Min: vec3.New(
			math.Min(a.Min.X, b.Min.X),
			math.Min(a.Min.Y, b.Min.Y),
			math.Min(a.Min.Z, b.Min.Z),
		),
		Max: vec3.New(
			math.Max(a.Max.X, b.Max.X),
			math.Max(a.Max.Y, b.Max.Y),
			math.Max(a.Max.Z, b.Max.Z),
		),
	}
}
