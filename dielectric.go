package main

import (
	"math"
	"math/rand"
)

type Dielectric struct {
	RefIdx float64 // Index of Refraction
}

// Schlick's approximation for reflectance
func reflectance(cosine, refIdx float64) float64 {
	r0 := (1 - refIdx) / (1 + refIdx)
	r0 = r0 * r0
	return r0 + (1-r0)*math.Pow(1-cosine, 5)
}

func (d Dielectric) Scatter(
	rIn Ray,
	rec HitRecord,
) (Color, Ray, bool) {

	attenuation := NewVec3(1.0, 1.0, 1.0)

	var refractionRatio float64
	if rec.FrontFace {
		refractionRatio = 1.0 / d.RefIdx
	} else {
		refractionRatio = d.RefIdx
	}

	unitDir := rIn.Direction.Normalize()
	cosTheta := math.Min(unitDir.MulScalar(-1).Dot(rec.Normal), 1.0)
	sinTheta := math.Sqrt(1.0 - cosTheta*cosTheta)

	cannotRefract := refractionRatio*sinTheta > 1.0
	var direction Vec3

	if cannotRefract || reflectance(cosTheta, refractionRatio) > rand.Float64() {
		direction = Reflect(unitDir, rec.Normal)
	} else {
		direction = Refract(unitDir, rec.Normal, refractionRatio)
	}

	scattered := NewRay(rec.Point, direction)
	return attenuation, scattered, true
}
