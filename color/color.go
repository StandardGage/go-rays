package color

import "gorays/vec3"

type Color = vec3.Vec3

func New(r, g, b float64) Color {
	return vec3.New(clamp(r, 0, 255), clamp(g, 0, 255), clamp(b, 0, 255))
}

func clamp(x, min, max float64) float64 {
	if x < min {
		return min
	}
	if x > max {
		return max
	}
	return x
}
