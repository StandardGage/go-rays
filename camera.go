package main

type Camera struct {
	Origin          Vec3
	Horizontal      Vec3
	Vertical        Vec3
	LowerLeftCorner Vec3
}

func NewCamera(aspectRatio float64) Camera {
	viewportHeight := 2.0
	viewportWidth := aspectRatio * viewportHeight
	focalLength := 1.0

	origin := NewVec3(0, 0, 0)

	horizontal := NewVec3(viewportWidth, 0, 0)
	vertical := NewVec3(0, viewportHeight, 0)

	lowerLeftCorner := origin.
		Sub(horizontal.DivScalar(2)).
		Sub(vertical.DivScalar(2)).
		Sub(NewVec3(0, 0, focalLength))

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
