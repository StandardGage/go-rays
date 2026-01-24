package scene

import (
	"gorays/vec3"
)

// Model is a collection of triangles in local space
type Model struct {
	Triangles []Triangle
}

// Instance returns a transformed copy of the model
func (m *Model) Instance(position, scale vec3.Vec3) []Triangle {
	transformed := make([]Triangle, len(m.Triangles))
	for i, tri := range m.Triangles {
		transformed[i] = Triangle{
			V0:       tri.V0.Mul(scale).Add(position),
			V1:       tri.V1.Mul(scale).Add(position),
			V2:       tri.V2.Mul(scale).Add(position),
			Material: tri.Material,
		}
	}
	return transformed
}
