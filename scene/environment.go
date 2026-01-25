package scene

import (
	"gorays/color"
	"gorays/core"
)

type Scene struct {
	World       core.Hittable
	Environment Environment
	Lights      []Rect
}

type Environment interface {
	EmitColor(r core.Ray) color.Color
}

func BlackEnvironment() Environment {
	return blackEnvironment{}
}

type blackEnvironment struct{}

func (b blackEnvironment) EmitColor(r core.Ray) color.Color {
	return color.New(0, 0, 0)
}

func SkyEnvironment() Environment {
	return skyEnvironment{}
}

type skyEnvironment struct{}

func (s skyEnvironment) EmitColor(r core.Ray) color.Color {
	unitDirection := r.Direction.Normalize()
	t := 0.5 * (unitDirection.Y + 1.0)
	white := color.New(1.0, 1.0, 1.0)
	blue := color.New(0.5, 0.7, 1.0)
	return white.MulScalar(1.0 - t).Add(blue.MulScalar(t))
}
