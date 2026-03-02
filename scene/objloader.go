package scene

import (
	"fmt"
	"gorays/core"
	"gorays/vec3"
	"math"
	"strconv"
	"strings"
)

func LoadOBJ(content string, position, rotation vec3.Vec3, scaleXYZ vec3.Vec3, mat core.Material, smoothShading bool) ([]core.Hittable, error) {
	var verts []vec3.Vec3 // 1-indexed (OBJ convention)
	var norms []vec3.Vec3 // 1-indexed

	verts = append(verts, vec3.Vec3{})
	norms = append(norms, vec3.Vec3{})

	type faceVert struct{ v, n int }
	type face struct{ a, b, c faceVert }
	var faces []face

	for _, rawLine := range strings.Split(content, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}

		switch fields[0] {
		case "v":
			if len(fields) < 4 {
				continue
			}
			x, err1 := strconv.ParseFloat(fields[1], 64)
			y, err2 := strconv.ParseFloat(fields[2], 64)
			z, err3 := strconv.ParseFloat(fields[3], 64)
			if err1 != nil || err2 != nil || err3 != nil {
				continue
			}
			verts = append(verts, vec3.New(x, y, z))

		case "vn":
			if len(fields) < 4 {
				continue
			}
			x, err1 := strconv.ParseFloat(fields[1], 64)
			y, err2 := strconv.ParseFloat(fields[2], 64)
			z, err3 := strconv.ParseFloat(fields[3], 64)
			if err1 != nil || err2 != nil || err3 != nil {
				continue
			}
			norms = append(norms, vec3.New(x, y, z))

		case "f":
			if len(fields) < 4 {
				continue
			}
			parseFaceVert := func(tok string) faceVert {
				parts := strings.Split(tok, "/")
				vi, _ := strconv.Atoi(parts[0])
				if vi < 0 {
					vi = len(verts) + vi
				}
				var ni int
				if len(parts) >= 3 && parts[2] != "" {
					ni, _ = strconv.Atoi(parts[2])
					if ni < 0 {
						ni = len(norms) + ni
					}
				}
				return faceVert{vi, ni}
			}

			fverts := make([]faceVert, 0, len(fields)-1)
			for _, tok := range fields[1:] {
				fv := parseFaceVert(tok)
				if fv.v > 0 {
					fverts = append(fverts, fv)
				}
			}
			if len(fverts) < 3 {
				continue
			}
			for i := 1; i < len(fverts)-1; i++ {
				faces = append(faces, face{fverts[0], fverts[i], fverts[i+1]})
			}
		}
	}

	if len(verts) <= 1 {
		return nil, fmt.Errorf("OBJ file contains no vertices")
	}
	if len(faces) == 0 {
		return nil, fmt.Errorf("OBJ file contains no faces")
	}

	// Auto-normalize vertices to unit extent centered at origin, then apply scale/rotate/translate.
	minV := vec3.New(math.MaxFloat64, math.MaxFloat64, math.MaxFloat64)
	maxV := vec3.New(-math.MaxFloat64, -math.MaxFloat64, -math.MaxFloat64)
	for _, v := range verts[1:] {
		minV.X = math.Min(minV.X, v.X)
		minV.Y = math.Min(minV.Y, v.Y)
		minV.Z = math.Min(minV.Z, v.Z)
		maxV.X = math.Max(maxV.X, v.X)
		maxV.Y = math.Max(maxV.Y, v.Y)
		maxV.Z = math.Max(maxV.Z, v.Z)
	}
	center := minV.Add(maxV).MulScalar(0.5)
	extent := math.Max(maxV.X-minV.X, math.Max(maxV.Y-minV.Y, maxV.Z-minV.Z))
	if extent < 1e-12 {
		extent = 1.0
	}
	invExtent := 1.0 / extent

	transformed := make([]vec3.Vec3, len(verts))
	for i, v := range verts {
		if i == 0 {
			continue
		}
		n := v.Sub(center).MulScalar(invExtent)
		n.X *= scaleXYZ.X
		n.Y *= scaleXYZ.Y
		n.Z *= scaleXYZ.Z
		n = n.Rotate(rotation)
		n = n.Add(position)
		transformed[i] = n
	}

	// Transform normals: inverse-transpose of scale matrix (divide by scale), then rotate, then normalize.
	// Translation and centering do not apply to direction vectors.
	transformedNorms := make([]vec3.Vec3, len(norms))
	for i, n := range norms {
		if i == 0 {
			continue
		}
		n.X /= scaleXYZ.X
		n.Y /= scaleXYZ.Y
		n.Z /= scaleXYZ.Z
		transformedNorms[i] = n.Rotate(rotation).Normalize()
	}

	out := make([]core.Hittable, 0, len(faces))
	for _, f := range faces {
		if f.a.v <= 0 || f.a.v >= len(verts) ||
			f.b.v <= 0 || f.b.v >= len(verts) ||
			f.c.v <= 0 || f.c.v >= len(verts) {
			continue // skip bad indices
		}
		va, vb, vc := transformed[f.a.v], transformed[f.b.v], transformed[f.c.v]

		if smoothShading &&
			f.a.n > 0 && f.a.n < len(norms) &&
			f.b.n > 0 && f.b.n < len(norms) &&
			f.c.n > 0 && f.c.n < len(norms) {
			na, nb, nc := transformedNorms[f.a.n], transformedNorms[f.b.n], transformedNorms[f.c.n]
			out = append(out, NewSmoothTriangle(va, vb, vc, na, nb, nc, mat))
		} else {
			out = append(out, NewTriangle(va, vb, vc, mat))
		}
	}

	if len(out) == 0 {
		return nil, fmt.Errorf("OBJ produced no valid triangles")
	}
	return out, nil
}
