package core

import (
	"gorays/vec3"
)

/*
Attenuation - color multiplier for scattered ray
Scattered - the scattered ray
Ok - whether the ray was scattered
*/

type Material interface {
	Scatter(rIn Ray, rec HitRecord) (attenuation vec3.Vec3, scattered Ray, ok bool)
	Emitted(u, v float64, p vec3.Vec3) vec3.Vec3
}
