package scene

import (
	"fmt"
	"gorays/core"
	"gorays/vec3"
	"math"
	"strconv"
	"strings"
)

func LoadOBJ(content string, position, rotation vec3.Vec3, scaleXYZ vec3.Vec3, mat core.Material) ([]core.Hittable, error) {
	var verts []vec3.Vec3 // 1-indexed (OBJ convention)

	verts = append(verts, vec3.Vec3{})

	type face struct{ a, b, c int }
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

		case "f":
			if len(fields) < 4 {
				continue
			}
			indices := make([]int, 0, len(fields)-1)
			for _, tok := range fields[1:] {
				parts := strings.Split(tok, "/")
				idx, err := strconv.Atoi(parts[0])
				if err != nil {
					continue
				}
				if idx < 0 {
					// Negative index: relative to end of vertex list
					idx = len(verts) + idx
				}
				indices = append(indices, idx)
			}
			if len(indices) < 3 {
				continue
			}
			for i := 1; i < len(indices)-1; i++ {
				faces = append(faces, face{indices[0], indices[i], indices[i+1]})
			}
		}
	}

	if len(verts) <= 1 {
		return nil, fmt.Errorf("OBJ file contains no vertices")
	}
	if len(faces) == 0 {
		return nil, fmt.Errorf("OBJ file contains no faces")
	}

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

	out := make([]core.Hittable, 0, len(faces))
	for _, f := range faces {
		if f.a <= 0 || f.a >= len(verts) ||
			f.b <= 0 || f.b >= len(verts) ||
			f.c <= 0 || f.c >= len(verts) {
			continue // skip bad indices
		}
		out = append(out, NewTriangle(transformed[f.a], transformed[f.b], transformed[f.c], mat))
	}

	if len(out) == 0 {
		return nil, fmt.Errorf("OBJ produced no valid triangles")
	}
	return out, nil
}
