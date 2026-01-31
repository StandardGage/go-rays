package scene

import (
	"gorays/core"
	"gorays/vec3"
	"math"
)

type Rect struct {
	Origin        vec3.Vec3 // corner point
	Edge1         vec3.Vec3 // edge vector along one side
	Edge2         vec3.Vec3 // edge vector along other side
	Normal        vec3.Vec3 // precomputed normal vector
	Edge1LenSq    float64   // squared length of Edge1
	Edge2LenSq    float64   // squared length of Edge2
	InvEdge1LenSq float64   // inverse squared length of Edge1
	InvEdge2LenSq float64   // inverse squared length of Edge2
	BBox          core.AABB // bounding box
	Material      core.Material
}

func NewRect(origin, edge1, edge2 vec3.Vec3, material core.Material) Rect {
	normal := edge1.Cross(edge2).Normalize()
	edge1LenSq := edge1.Dot(edge1)
	edge2LenSq := edge2.Dot(edge2)
	invEdge1LenSq := 1.0 / edge1LenSq
	invEdge2LenSq := 1.0 / edge2LenSq

	epsilon := 0.0001
	minVec := vec3.New(
		min(origin.X, origin.X+edge1.X, origin.X+edge2.X)-epsilon,
		min(origin.Y, origin.Y+edge1.Y, origin.Y+edge2.Y)-epsilon,
		min(origin.Z, origin.Z+edge1.Z, origin.Z+edge2.Z)-epsilon,
	)
	maxVec := vec3.New(
		max(origin.X, origin.X+edge1.X, origin.X+edge2.X)+epsilon,
		max(origin.Y, origin.Y+edge1.Y, origin.Y+edge2.Y)+epsilon,
		max(origin.Z, origin.Z+edge1.Z, origin.Z+edge2.Z)+epsilon,
	)
	bbox := core.AABB{Min: minVec, Max: maxVec}

	return Rect{
		Origin:        origin,
		Edge1:         edge1,
		Edge2:         edge2,
		Normal:        normal,
		Edge1LenSq:    edge1LenSq,
		Edge2LenSq:    edge2LenSq,
		InvEdge1LenSq: invEdge1LenSq,
		InvEdge2LenSq: invEdge2LenSq,
		BBox:          bbox,
		Material:      material,
	}
}

func (r Rect) Hit(ray core.Ray, tMin, tMax float64, rec *core.HitRecord) bool {

	denom := ray.Direction.Dot(r.Normal)
	if math.Abs(denom) < 1e-8 {
		return false // ray parallel to rectangle
	}

	// Compute t to find intersection point
	t := (r.Origin.Sub(ray.Origin)).Dot(r.Normal) / denom
	if t < tMin || t > tMax {
		return false
	}

	p := ray.At(t)
	local := p.Sub(r.Origin)

	// project point onto the edges
	u := local.Dot(r.Edge1) * r.InvEdge1LenSq
	v := local.Dot(r.Edge2) * r.InvEdge2LenSq

	if u < 0 || u > 1 || v < 0 || v > 1 {
		return false
	}

	rec.T = t
	rec.Point = p
	rec.SetFaceNormal(ray, r.Normal)
	rec.Material = r.Material
	rec.Object = r
	return true
}

func (r Rect) BoundingBox() core.AABB {
	return r.BBox
}
