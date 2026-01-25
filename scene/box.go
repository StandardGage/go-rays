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
}

func NewBox(origin, size vec3.Vec3, rotation vec3.Vec3, material core.Material) *Box {
	min := origin
	max := origin.Add(size)

	x := vec3.New(max.X-min.X, 0, 0)
	y := vec3.New(0, max.Y-min.Y, 0)
	z := vec3.New(0, 0, max.Z-min.Z)

	sides := []Rect{
		// front (+Z)
		{
			Origin:   vec3.New(min.X, min.Y, max.Z),
			Edge1:    x,
			Edge2:    y,
			Material: material,
		},
		// back (-Z)
		{
			Origin:   vec3.New(max.X, min.Y, min.Z),
			Edge1:    x.MulScalar(-1),
			Edge2:    y,
			Material: material,
		},
		// right (+X)
		{
			Origin:   vec3.New(max.X, min.Y, max.Z),
			Edge1:    z.MulScalar(-1),
			Edge2:    y,
			Material: material,
		},
		// left (-X)
		{
			Origin:   vec3.New(min.X, min.Y, min.Z),
			Edge1:    z,
			Edge2:    y,
			Material: material,
		},
		// top (+Y)
		{
			Origin:   vec3.New(min.X, max.Y, max.Z),
			Edge1:    x,
			Edge2:    z.MulScalar(-1),
			Material: material,
		},
		// bottom (-Y)
		{
			Origin:   vec3.New(min.X, min.Y, min.Z),
			Edge1:    x,
			Edge2:    z,
			Material: material,
		},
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
	return core.AABB{
		Min: b.Origin,
		Max: b.Origin.Add(b.Size),
	}
}
