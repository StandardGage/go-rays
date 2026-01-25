package material

import (
	"gorays/color"
	"gorays/core"
	"gorays/vec3"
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
	rIn core.Ray,
	rec core.HitRecord,
	rng *rand.Rand,
) (color.Color, core.Ray, bool) {

	attenuation := color.New(1.0, 1.0, 1.0)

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
	var direction vec3.Vec3

	if cannotRefract || reflectance(cosTheta, refractionRatio) > rand.Float64() {
		direction = vec3.Reflect(unitDir, rec.Normal)
	} else {
		direction = vec3.Refract(unitDir, rec.Normal, refractionRatio)
	}

	scattered := core.NewRay(rec.Point, direction)
	// fmt.Fprintf(os.Stderr, "Dielectric Scatter: rIn=%v rec.Normal=%v direction=%v\n", rIn.Direction, rec.Normal, direction)
	return attenuation, scattered, true
}

func (d Dielectric) Emitted(rec core.HitRecord) color.Color {
	return color.New(0, 0, 0)
}
