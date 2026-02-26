package core

import (
	"math/rand"
	"sort"
)

type BVHNode struct {
	Left, Right Hittable
	Box         AABB
}

func NewBVH(objects []Hittable) Hittable {
	return buildBVH(objects, 0, len(objects))
}

func buildBVH(objects []Hittable, start, end int) Hittable {
	n := end - start
	if n == 0 {
		return (*BVHNode)(nil)
	}

	axis := rand.Intn(3)

	sort.Slice(objects[start:end], func(i, j int) bool {
		boxA := objects[start+i].BoundingBox()
		boxB := objects[start+j].BoundingBox()
		return boxA.Min.Axis(axis) < boxB.Min.Axis(axis)
	})

	var left, right Hittable

	if n == 1 {
		left = objects[start]
		right = objects[start]
	} else if n == 2 {
		left = objects[start]
		right = objects[start+1]
	} else {
		mid := start + n/2
		left = buildBVH(objects, start, mid)
		right = buildBVH(objects, mid, end)
	}

	boxLeft := left.BoundingBox()
	boxRight := right.BoundingBox()

	return &BVHNode{
		Left:  left,
		Right: right,
		Box:   SurroundingBox(boxLeft, boxRight),
	}
}

func (n *BVHNode) Hit(r Ray, tMin, tMax float64, rec *HitRecord) bool {
	if n == nil {
		return false
	}
	if !n.Box.Hit(r, tMin, tMax) {
		return false
	}

	if n.Left == nil || n.Right == nil {
		return false
	}

	hitLeft := n.Left.Hit(r, tMin, tMax, rec)

	rightMax := tMax
	if hitLeft {
		rightMax = rec.T
	}
	hitRight := n.Right.Hit(r, tMin, rightMax, rec)

	return hitLeft || hitRight
}

func (n *BVHNode) BoundingBox() AABB {
	return n.Box
}

func NewWorld(objects []Hittable) Hittable {
	return NewBVH(objects)
}
