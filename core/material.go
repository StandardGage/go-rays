package core

import (
	"gorays/color"
	"gorays/vec3"
	"math/rand"
)

/*
Attenuation - color multiplier for scattered ray
Scattered - the scattered ray
Ok - whether the ray was scattered
*/

type Material interface {
	Scatter(rIn Ray, rec HitRecord, rng *rand.Rand) (attenuation vec3.Vec3, scattered Ray, ok bool)
	Emission(rec HitRecord) vec3.Vec3
	IsEmissive() bool
	IsDelta() bool
	BRDF(
		rIn Ray,
		rec HitRecord,
		outDir vec3.Vec3,
	) color.Color

	PDF(
		rIn Ray,
		rec HitRecord,
		outDir vec3.Vec3,
	) float64
}
