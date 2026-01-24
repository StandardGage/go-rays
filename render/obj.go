package render

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"gorays/core"
	"gorays/scene"
	"gorays/vec3"
)

// LoadOBJ loads a triangulated OBJ file and returns a slice of Triangle
func LoadOBJModel(path string, material core.Material) (*scene.Model, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open OBJ file: %v", err)
	}
	defer file.Close()

	var vertices []vec3.Vec3
	var triangles []scene.Triangle

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		fields := strings.Fields(line)
		switch fields[0] {
		case "v": // vertex
			if len(fields) < 4 {
				return nil, fmt.Errorf("invalid vertex line: %s", line)
			}
			x, _ := strconv.ParseFloat(fields[1], 64)
			y, _ := strconv.ParseFloat(fields[2], 64)
			z, _ := strconv.ParseFloat(fields[3], 64)
			vertices = append(vertices, vec3.New(x, y, z))
		case "f": // face (polygon)
			if len(fields) < 4 {
				return nil, fmt.Errorf("invalid face line: %s", line)
			}

			// Parse indices
			idx := make([]int, len(fields)-1)
			for i := 1; i < len(fields); i++ {
				parts := strings.Split(fields[i], "/")
				val, err := strconv.Atoi(parts[0])
				if err != nil {
					return nil, fmt.Errorf("invalid face index: %v", err)
				}
				idx[i-1] = val - 1
			}

			// Fan triangulation
			for i := 1; i < len(idx)-1; i++ {
				triangles = append(triangles, scene.Triangle{
					V0:       vertices[idx[0]],
					V1:       vertices[idx[i]],
					V2:       vertices[idx[i+1]],
					Material: material,
				})
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading OBJ file: %v", err)
	}

	return &scene.Model{Triangles: triangles}, nil
}
