package core

import "gorays/vec3"

type Ray struct {
	Origin    vec3.Vec3
	Direction vec3.Vec3
}

func NewRay(origin, direction vec3.Vec3) Ray {
	return Ray{
		Origin:    origin,
		Direction: direction,
	}
}

func (r Ray) At(t float64) vec3.Vec3 {
	return r.Origin.Add(r.Direction.MulScalar((t)))
}
