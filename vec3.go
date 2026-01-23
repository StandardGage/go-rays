package main

import "math"

type Vec3 struct {
	X, Y, Z float64
}

func NewVec3(x, y, z float64) Vec3 {
	return Vec3{x, y, z}
}

func (v Vec3) Add(u Vec3) Vec3 {
	return Vec3{
		v.X + u.X,
		v.Y + u.Y,
		v.Z + u.Z,
	}
}

func (v Vec3) Sub(u Vec3) Vec3 {
	return Vec3{
		v.X - u.X,
		v.Y - u.Y,
		v.Z - u.Z,
	}
}

func (v Vec3) MulScalar(t float64) Vec3 {
	return Vec3{
		v.X * t,
		v.Y * t,
		v.Z * t,
	}
}

func (v Vec3) DivScalar(t float64) Vec3 {
	return v.MulScalar(1.0 / t)
}

func (v Vec3) Dot(u Vec3) float64 {
	return v.X*u.X + v.Y*u.Y + v.Z*u.Z
}

func (v Vec3) Cross(u Vec3) Vec3 {
	return Vec3{
		v.Y*u.Z - v.Z*u.Y,
		v.Z*u.X - v.X*u.Z,
		v.X*u.Y - v.Y*u.X,
	}
}

func (v Vec3) LengthSquared() float64 {
	return v.Dot(v)
}

func (v Vec3) Length() float64 {
	return math.Sqrt(v.LengthSquared())
}

// don't normalize a zero vector
func (v Vec3) Normalize() Vec3 {
	return v.DivScalar((v.Length()))
}