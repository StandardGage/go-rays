package render

import (
	"gorays/color"
	"gorays/core"
	"gorays/scene"
	"gorays/vec3"

	"math"
	"math/rand"
)

// RayColor computes the color seen along ray r in the scene (BVH root)
func RayColor(r core.Ray, scene scene.Scene, depth int, rng *rand.Rand) color.Color {
	if depth <= 0 {
		return color.New(0, 0, 0)
	}

	var rec core.HitRecord
	if !scene.World.Hit(r, 0.001, math.Inf(1), &rec) {
		// background (you may want pure black for Cornell box)
		return scene.Environment.EmitColor(r)
	}

	// Safe: we only reach here if we hit something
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

// RayColorRR computes color with Russian roulette termination
func RayColorRR(r core.Ray, scene scene.Scene, maxDepth, maxLightDepth int, rng *rand.Rand) color.Color {
	L := color.New(0, 0, 0)
	throughput := color.New(1, 1, 1)
	ray := r

	for bounce := 0; bounce < maxDepth; bounce++ {
		var rec core.HitRecord
		if !scene.World.Hit(ray, 0.001, math.Inf(1), &rec) {
			L = L.Add(throughput.Mul(scene.Environment.EmitColor(ray)))
			break
		}

		// Add emission if hitting a light
		if rec.Material.IsEmissive() {
			L = L.Add(throughput.Mul(rec.Material.Emission(rec)))
			break
		}

		// Next Event Estimation for non-delta materials
		if !rec.Material.IsDelta() && len(scene.Lights) > 0 {
			// Randomly pick one light per bounce
			lightIndex := rng.Intn(len(scene.Lights))
			light := scene.Lights[lightIndex]
			lightPickPdf := 1.0 / float64(len(scene.Lights))

			nSamples := maxLightDepth // number of samples for this light
			for s := 0; s < nSamples; s++ {
				dir, pdfLight, Le, ok := SampleRectLight(rec, light, scene.World, rng)
				if !ok || pdfLight <= 0 {
					continue
				}

				f := rec.Material.BRDF(ray, rec, dir)
				pdfBsdf := rec.Material.PDF(ray, rec, dir)

				cosTheta := rec.Normal.Dot(dir)
				if cosTheta > 0 {
					w := pdfLight / (pdfLight + pdfBsdf) // balance heuristic
					L = L.Add(
						throughput.
							Mul(f).
							Mul(Le).
							MulScalar(cosTheta * w / (pdfLight * lightPickPdf * float64(nSamples))),
					)
				}
			}
		}

		// Scatter ray
		atten, scattered, ok := rec.Material.Scatter(ray, rec, rng)
		if !ok {
			break
		}

		throughput = throughput.Mul(atten)

		// Russian roulette termination
		p := math.Max(throughput.X, math.Max(throughput.Y, throughput.Z))
		p = math.Min(p, 0.93)
		if bounce > 3 && rng.Float64() > p {
			break
		}
		throughput = throughput.DivScalar(p)

		ray = scattered
	}

	return L
}

// RandomInHemisphere returns a random unit vector in the hemisphere of a normal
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
