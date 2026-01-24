package color

import "gorays/vec3"

type Color = vec3.Vec3

func New(r, g, b float64) Color {
	return vec3.New(r, g, b)
}
