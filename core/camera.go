package core

import (
	"gorays/vec3"
	"math"
)

type Camera struct {
	Origin          vec3.Vec3
	LowerLeftCorner vec3.Vec3
	Horizontal      vec3.Vec3
	Vertical        vec3.Vec3
}

func NewCamera(
	lookFrom vec3.Vec3,
	lookAt vec3.Vec3,
	vUp vec3.Vec3,
	vfov float64,      // vertical field of view (degrees)
	aspectRatio float64,
) Camera {

	theta := vfov * math.Pi / 180.0
	h := math.Tan(theta / 2)

	viewportHeight := 2.0 * h
	viewportWidth := aspectRatio * viewportHeight

	w := lookFrom.Sub(lookAt).Normalize()
	u := vUp.Cross(w).Normalize()
	v := w.Cross(u)

	origin := lookFrom
	horizontal := u.MulScalar(viewportWidth)
	vertical := v.MulScalar(viewportHeight)

	lowerLeftCorner := origin.
		Sub(horizontal.MulScalar(0.5)).
		Sub(vertical.MulScalar(0.5)).
		Sub(w)

	return Camera{
		Origin:          origin,
		LowerLeftCorner: lowerLeftCorner,
		Horizontal:      horizontal,
		Vertical:        vertical,
	}
}

func (c Camera) GetRay(u, v float64) Ray {
	dir := c.LowerLeftCorner.
		Add(c.Horizontal.MulScalar(u)).
		Add(c.Vertical.MulScalar(v)).
		Sub(c.Origin)

	return NewRay(c.Origin, dir)
}

// NewCameraSimple creates a camera with simplified parameters.
// lookFrom: camera position
// lookAt: point the camera is looking at
// vfov: vertical field of view in degrees (default: 40)
// aspectRatio: aspect ratio of the image (default: 1.0)
func NewCameraSimple(lookFrom, lookAt vec3.Vec3, vfov, aspectRatio float64) Camera {
	vUp := vec3.New(0, 1, 0)
	return NewCamera(lookFrom, lookAt, vUp, vfov, aspectRatio)
}