package vec3

import (
	"math"
	"math/rand"
)

type Vec3 struct {
	X, Y, Z float64
}

func randFloat(min, max float64) float64 {
	return min + rand.Float64()*(max-min)
}

func New(x, y, z float64) Vec3 {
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

func (v Vec3) Mul(u Vec3) Vec3 {
	return Vec3{
		v.X * u.X,
		v.Y * u.Y,
		v.Z * u.Z,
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

func RandomInUnitSphere() Vec3 {
	for {
		p := New(
			randFloat(-1, 1),
			randFloat(-1, 1),
			randFloat(-1, 1),
		)
		if p.LengthSquared() < 1 {
			return p
		}
	}
}

func RandomUnitVector() Vec3 {
	return RandomInUnitSphere().Normalize()
}

func Reflect(v, n Vec3) Vec3 {
	return v.Sub(n.MulScalar(2 * v.Dot(n)))
}

func Refract(uv, n Vec3, etaiOverEtat float64) Vec3 {
	cosTheta := math.Min(uv.MulScalar(-1).Dot(n), 1.0)
	rOutPerp := uv.Add(n.MulScalar(cosTheta)).MulScalar(etaiOverEtat)
	rOutParallel := n.MulScalar(-math.Sqrt(math.Abs(1.0 - rOutPerp.LengthSquared())))

	// Debug log
	// fmt.Fprintf(os.Stderr, "Refract: uv=%v n=%v eta=%v cosTheta=%v rOutPerp=%v rOutParallel=%v\n",
	// 	uv, n, etaiOverEtat, cosTheta, rOutPerp, rOutParallel)
	return rOutPerp.Add(rOutParallel)
}

func (v Vec3) Axis(i int) float64 {
	switch i {
	case 0:
		return v.X
	case 1:
		return v.Y
	case 2:
		return v.Z
	default:
		panic("Axis index out of range")
	}
}

func (v Vec3) RotateX(theta float64) Vec3 {
	cos := math.Cos(theta)
	sin := math.Sin(theta)
	return New(
		v.X,
		cos*v.Y-sin*v.Z,
		sin*v.Y+cos*v.Z,
	)
}

func (v Vec3) RotateY(theta float64) Vec3 {
	cos := math.Cos(theta)
	sin := math.Sin(theta)
	return New(
		cos*v.X+sin*v.Z,
		v.Y,
		-cos*v.Z+sin*v.X,
	)
}

func (v Vec3) RotateZ(theta float64) Vec3 {
	cos := math.Cos(theta)
	sin := math.Sin(theta)
	return New(
		cos*v.X-sin*v.Y,
		sin*v.X+cos*v.Y,
		v.Z,
	)
}

func (v Vec3) Rotate(rotation Vec3) Vec3 {
	v = v.RotateX(rotation.X)
	v = v.RotateY(rotation.Y)
	v = v.RotateZ(rotation.Z)
	return v
}
