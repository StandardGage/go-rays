package scene

import (
	"gorays/core"
	"gorays/vec3"
	"math"
)

// Ellipsoid is an axis-aligned ellipsoid with semi-axes (A, B, C).
// It generalises Sphere: when A=B=C it is numerically identical.
//
// Hit algorithm: transform the ray into the unit-sphere space defined by
// dividing each component by the corresponding semi-axis, solve the
// sphere intersection, then recover the world-space hit point and compute
// the exact gradient normal.
type Ellipsoid struct {
	Center   vec3.Vec3
	HalfAxes vec3.Vec3 // semi-axes a, b, c  (radius × scale per axis)
	Mat      core.Material
	bbox     core.AABB
}

func NewEllipsoid(center, halfAxes vec3.Vec3, mat core.Material) *Ellipsoid {
	return &Ellipsoid{
		Center:   center,
		HalfAxes: halfAxes,
		Mat:      mat,
		bbox: core.AABB{
			Min: center.Sub(halfAxes),
			Max: center.Add(halfAxes),
		},
	}
}

func (e *Ellipsoid) Hit(r core.Ray, tMin, tMax float64, rec *core.HitRecord) bool {
	// Map ray into the space where the ellipsoid is a unit sphere.
	inv := vec3.New(1/e.HalfAxes.X, 1/e.HalfAxes.Y, 1/e.HalfAxes.Z)
	oc := r.Origin.Sub(e.Center)
	d := vec3.New(r.Direction.X*inv.X, r.Direction.Y*inv.Y, r.Direction.Z*inv.Z)
	o := vec3.New(oc.X*inv.X, oc.Y*inv.Y, oc.Z*inv.Z)

	a := d.Dot(d)
	halfB := o.Dot(d)
	c := o.Dot(o) - 1.0
	disc := halfB*halfB - a*c
	if disc < 0 {
		return false
	}

	sqrtd := math.Sqrt(disc)
	root := (-halfB - sqrtd) / a
	if root < tMin || root > tMax {
		root = (-halfB + sqrtd) / a
		if root < tMin || root > tMax {
			return false
		}
	}

	rec.T = root
	rec.Point = r.At(rec.T)

	// Outward normal = gradient of F(p) = ((p-c)/halfAxes)^2 - 1
	// ∇F = 2*(p-c) / halfAxes^2  →  normalise
	diff := rec.Point.Sub(e.Center)
	outwardNormal := vec3.New(
		diff.X/(e.HalfAxes.X*e.HalfAxes.X),
		diff.Y/(e.HalfAxes.Y*e.HalfAxes.Y),
		diff.Z/(e.HalfAxes.Z*e.HalfAxes.Z),
	).Normalize()

	rec.SetFaceNormal(r, outwardNormal)
	rec.Material = e.Mat
	rec.Object = e
	return true
}

func (e *Ellipsoid) BoundingBox() core.AABB {
	return e.bbox
}
