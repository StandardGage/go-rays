package core

import (
	"gorays/vec3"
	"math"
)

type Camera struct {
	Origin          vec3.Vec3
	Horizontal      vec3.Vec3
	Vertical        vec3.Vec3
	LowerLeftCorner vec3.Vec3
}

func NewCamera(aspectRatio, verticalFOV float64) Camera {
	theta := verticalFOV * math.Pi / 180.0
	halfHeight := math.Tan(theta / 2)
	halfWidth := aspectRatio * halfHeight
	focalLength := 0.5

	origin := vec3.New(0, 0, 0)
	horizontal := vec3.New(2*halfWidth, 0, 0)
	vertical := vec3.New(0, 2*halfHeight, 0)
	lowerLeftCorner := origin.
		Sub(horizontal.DivScalar(2)).
		Sub(vertical.DivScalar(2)).
		Sub(vec3.New(0, 0, focalLength))

	return Camera{
		Origin:          origin,
		Horizontal:      horizontal,
		Vertical:        vertical,
		LowerLeftCorner: lowerLeftCorner,
	}
}

func (c Camera) GetRay(u, v float64) Ray {
	direction := c.LowerLeftCorner.
		Add(c.Horizontal.MulScalar(u)).
		Add(c.Vertical.MulScalar(v)).
		Sub(c.Origin)

	return NewRay(c.Origin, direction)
}
