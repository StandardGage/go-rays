package scene

import (
	"gorays/core"
	"gorays/vec3"
)

type Box struct {
	Origin   vec3.Vec3
	Size     vec3.Vec3 // scale along X, Y, Z
	Rotation vec3.Vec3 // Euler angles in radians
	Material core.Material
	Sides    []Rect
	BBox     core.AABB
}

func NewBox(origin, size vec3.Vec3, rotation vec3.Vec3, material core.Material) *Box {
	min := origin
	max := origin.Add(size)

	x := vec3.New(max.X-min.X, 0, 0)
	y := vec3.New(0, max.Y-min.Y, 0)
	z := vec3.New(0, 0, max.Z-min.Z)

	sides := []Rect{
		// front +Z
		NewRect(
			vec3.New(min.X, min.Y, max.Z),
			x,
			y,
			material,
		),
		// back (-Z)
		NewRect(
			vec3.New(max.X, min.Y, min.Z),
			x.MulScalar(-1),
			y,
			material,
		),
		// right (+X)
		NewRect(
			vec3.New(max.X, min.Y, max.Z),
			z.MulScalar(-1),
			y,
			material,
		),
		// left (-X)
		NewRect(
			vec3.New(max.X, min.Y, max.Z),
			z.MulScalar(-1),
			y,
			material,
		),
		// top (+Y)
		NewRect(
			vec3.New(max.X, min.Y, max.Z),
			z.MulScalar(-1),
			y,
			material,
		),
		// bottom (-Y)
		NewRect(
			vec3.New(min.X, min.Y, min.Z),
			z,
			y,
			material,
		),
	}

	center := origin.Add(size.MulScalar(0.5))

	for i := range sides {
		// Translate to origin
		sides[i].Origin = sides[i].Origin.Sub(center)

		// Rotate
		sides[i].Origin = sides[i].Origin.Rotate(rotation)
		sides[i].Edge1 = sides[i].Edge1.Rotate(rotation)
		sides[i].Edge2 = sides[i].Edge2.Rotate(rotation)
		// Translate back
		sides[i].Origin = sides[i].Origin.Add(center)
	}

	return &Box{
		Origin:   origin,
		Size:     size,
		Rotation: rotation,
		Material: material,
		Sides:    sides,
		BBox: core.AABB{
			Min: min,
			Max: max,
		},
	}
}

func (b *Box) Hit(r core.Ray, tMin, tMax float64, rec *core.HitRecord) bool {
	hitAnything := false
	closest := tMax

	var temp core.HitRecord

	for _, side := range b.Sides {
		if side.Hit(r, tMin, closest, &temp) {
			hitAnything = true
			closest = temp.T
			*rec = temp
		}
	}

	return hitAnything
}

func (b *Box) BoundingBox() core.AABB {
	return b.BBox
}
