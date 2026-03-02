package scene

import (
	"gorays/core"
	"gorays/vec3"
	"math"
)

type Triangle struct {
	V0, V1, V2 vec3.Vec3
	N0, N1, N2 vec3.Vec3 // per-vertex normals (used when smooth == true)
	smooth     bool
	Material   core.Material
	BBox       core.AABB
}

const aabbPad = 1e-4

func NewTriangle(v0, v1, v2 vec3.Vec3, material core.Material) *Triangle {
	minV := vec3.New(
		math.Min(v0.X, math.Min(v1.X, v2.X)),
		math.Min(v0.Y, math.Min(v1.Y, v2.Y)),
		math.Min(v0.Z, math.Min(v1.Z, v2.Z)),
	)
	maxV := vec3.New(
		math.Max(v0.X, math.Max(v1.X, v2.X)),
		math.Max(v0.Y, math.Max(v1.Y, v2.Y)),
		math.Max(v0.Z, math.Max(v1.Z, v2.Z)),
	)
	if maxV.X-minV.X < aabbPad {
		maxV.X = minV.X + aabbPad
	}
	if maxV.Y-minV.Y < aabbPad {
		maxV.Y = minV.Y + aabbPad
	}
	if maxV.Z-minV.Z < aabbPad {
		maxV.Z = minV.Z + aabbPad
	}
	return &Triangle{
		V0:       v0,
		V1:       v1,
		V2:       v2,
		Material: material,
		BBox:     core.AABB{Min: minV, Max: maxV},
	}
}

// NewSmoothTriangle creates a triangle that interpolates per-vertex normals
// using barycentric coordinates, producing smooth shading across the surface.
func NewSmoothTriangle(v0, v1, v2, n0, n1, n2 vec3.Vec3, material core.Material) *Triangle {
	t := NewTriangle(v0, v1, v2, material)
	t.N0, t.N1, t.N2 = n0, n1, n2
	t.smooth = true
	return t
}

func (t *Triangle) Hit(r core.Ray, tMin, tMax float64, rec *core.HitRecord) bool {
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

	var outwardNormal vec3.Vec3
	if t.smooth {
		w := 1.0 - u - v
		outwardNormal = t.N0.MulScalar(w).Add(t.N1.MulScalar(u)).Add(t.N2.MulScalar(v)).Normalize()
	} else {
		outwardNormal = e1.Cross(e2).Normalize()
	}

	rec.SetFaceNormal(r, outwardNormal)
	rec.Material = t.Material
	rec.Object = t
	return true
}

func (t *Triangle) BoundingBox() core.AABB {
	return t.BBox
}
