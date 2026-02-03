package render

import (
	"gorays/color"
	"gorays/core"
	"gorays/scene"
	"gorays/vec3"

	"math"
	"math/rand"
)

// computes the color seen along ray r in the scene (BVH root)
func RayColor(r core.Ray, scene scene.Scene, depth int, rng *rand.Rand) color.Color {
	if depth <= 0 {
		return color.New(0, 0, 0)
	}

	var rec core.HitRecord
	if !scene.World.Hit(r, 0.001, math.Inf(1), &rec) {
		// background
		return scene.Environment.EmitColor(r)
	}

	// only reach here if we hit something
	emitted := rec.Material.Emission(rec)

	atten, scattered, ok := rec.Material.Scatter(r, rec, rng)
	if !ok {
		// Light source: no scattering
		return emitted
	}

	return emitted.Add(
		atten.Mul(RayColor(scattered, scene, depth-1, rng)),
	)
}

// computes color with Russian roulette termination and MIS
func RayColorRR(r core.Ray, scene scene.Scene, maxDepth, maxLightDepth int, rng *rand.Rand) color.Color {

	L := color.New(0, 0, 0)
	throughput := color.New(1, 1, 1)
	ray := r

	for bounce := 0; bounce < maxDepth; bounce++ {

		var rec core.HitRecord
		if !scene.World.Hit(ray, 0.001, math.Inf(1), &rec) {
			// Ray escaped - add environment contribution
			L = L.Add(throughput.Mul(scene.Environment.EmitColor(ray)))
			break
		}

		// If we hit a light directly, add its emission and stop
		// (This handles camera rays and specular bounces hitting lights)
		if rec.Material.IsEmissive() {
			L = L.Add(throughput.Mul(rec.Material.Emission(rec)))
			break
		}

		// Next Event Estimation (NEE) - Direct lighting for non-delta materials
		if !rec.Material.IsDelta() && len(scene.Lights) > 0 {
			// Randomly pick one light
			lightIndex := rng.Intn(len(scene.Lights))
			light := scene.Lights[lightIndex]
			lightPickPdf := 1.0 / float64(len(scene.Lights))

			// Sample the light
			wi, pdfLight, Le, ok := SampleRectLightSolidAngle(
				rec,
				light,
				scene.World,
				rng,
			)
			if ok && pdfLight > 0 {
				f := rec.Material.BRDF(ray, rec, wi)
				cosTheta := rec.Normal.Dot(wi)

				if cosTheta > 0 {
					pdfBsdf := rec.Material.PDF(ray, rec, wi)
					pdfLight *= lightPickPdf

					// Power heuristic (MIS weight)
					w := (pdfLight * pdfLight) / (pdfLight*pdfLight + pdfBsdf*pdfBsdf)

					// Add direct lighting contribution
					L = L.Add(
						throughput.
							Mul(f).
							Mul(Le).
							MulScalar(cosTheta * w / pdfLight),
					)
				}
			}
		}

		// BSDF sampling for indirect illumination
		atten, scattered, ok := rec.Material.Scatter(ray, rec, rng)
		if !ok {
			break
		}

		// Delta materials (glass, perfect mirror) - special handling
		if rec.Material.IsDelta() {
			throughput = throughput.Mul(atten)
			ray = scattered
			continue
		}

		// Non-delta materials (diffuse, glossy)
		wi := scattered.Direction.Normalize()
		cosTheta := rec.Normal.Dot(wi)
		if cosTheta <= 0 {
			break
		}

		f := rec.Material.BRDF(ray, rec, wi)
		pdfBsdf := rec.Material.PDF(ray, rec, wi)
		if pdfBsdf <= 0 {
			break
		}

		// Check if BSDF sample hit a light (for MIS)
		if len(scene.Lights) > 0 {
			var lightRec core.HitRecord
			if scene.World.Hit(scattered, 0.001, math.Inf(1), &lightRec) && lightRec.Material.IsEmissive() {

				// Calculate the PDF of sampling this light point via NEE
				pdfLight := RectLightPDFSolidAngle(rec, lightRec, lightRec.Object)
				pdfLight *= 1.0 / float64(len(scene.Lights))

				// Power heuristic MIS weight
				w := (pdfBsdf * pdfBsdf) / (pdfBsdf*pdfBsdf + pdfLight*pdfLight)

				// Add light contribution with MIS weight
				// throughput already accounts for previous bounces
				L = L.Add(
					throughput.
						Mul(f).
						MulScalar(cosTheta / pdfBsdf).
						Mul(lightRec.Material.Emission(lightRec)).
						MulScalar(w),
				)

				// light got hit
				break
			}
		}

		// Update throughput for next bounce (indirect illumination)
		throughput = throughput.
			Mul(f).
			MulScalar(cosTheta / pdfBsdf)

		// Russian roulette path termination
		if bounce > 3 {
			// Survival probability based on throughput
			p := math.Max(throughput.X, math.Max(throughput.Y, throughput.Z))
			p = math.Min(p, 0.95)

			if rng.Float64() > p {
				break
			}
			// Boost throughput to maintain unbiased estimator
			throughput = throughput.DivScalar(p)
		}

		ray = scattered
	}

	return L
}

// reduces extreme bright pixels (fireflies) that cause noise
func ClampFireflies(c color.Color, maxLuminance float64) color.Color {
	luminance := 0.212671*c.X + 0.715160*c.Y + 0.072169*c.Z
	if luminance > maxLuminance {
		scale := maxLuminance / luminance
		return c.MulScalar(scale)
	}
	return c
}

// returns a random unit vector in the hemisphere of a normal
func RandomInHemisphere(normal vec3.Vec3) vec3.Vec3 {
	inUnitSphere := vec3.RandomInUnitSphere()
	if inUnitSphere.Dot(normal) > 0.0 {
		return inUnitSphere
	}
	return inUnitSphere.MulScalar(-1)
}

func RandomCosineDirection(rng *rand.Rand) vec3.Vec3 {
	r1 := rng.Float64()
	r2 := rng.Float64()
	phi := 2 * math.Pi * r1
	x := math.Cos(phi) * math.Sqrt(r2)
	y := math.Sin(phi) * math.Sqrt(r2)
	z := math.Sqrt(1 - r2) // this is cos(theta)

	return vec3.New(x, y, z)
}

func OrthonormalBasis(n vec3.Vec3) (u, v, w vec3.Vec3) {
	w = n
	a := vec3.New(1, 0, 0)
	if math.Abs(w.X) > 0.9 {
		a = vec3.New(0, 1, 0)
	}
	u = w.Cross(a).Normalize()
	v = w.Cross(u)
	return
}

func RandomCosineHemisphere(normal vec3.Vec3, rng *rand.Rand) vec3.Vec3 {
	u, v, w := OrthonormalBasis(normal)
	dir := RandomCosineDirection(rng)
	return u.MulScalar(dir.X).Add(v.MulScalar(dir.Y)).Add(w.MulScalar(dir.Z)).Normalize()
}
