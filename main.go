package main

import (
	"math"
	"os"
)

func rayColor(r Ray) Color {
	sphere := Sphere{
		Center: NewVec3(0, 0, -1),
		Radius: 0.5,
	}

	if rec, ok := sphere.Hit(r, 0.001, math.Inf(1)); ok {
		// visualize normals
		return rec.Normal.Add(NewVec3(1, 1, 1)).MulScalar(0.5)
	}

	// background
	unitDir := r.Direction.Normalize()
	t := 0.5 * (unitDir.Y + 1.0)
	return NewVec3(1, 1, 1).
		MulScalar(1.0 - t).
		Add(NewVec3(0.5, 0.7, 1.0).MulScalar(t))
}

func main() {
	aspectRatio := 16.0 / 9.0
	imageWidth := 400
	imageHeight := int(float64(imageWidth) / aspectRatio)

	camera := NewCamera(aspectRatio)

	pixels := make([]Color, imageWidth*imageHeight)

	for j := 0; j < imageHeight; j++ {
		for i := 0; i < imageWidth; i++ {
			u := float64(i) / float64(imageWidth-1)
			v := float64(j) / float64(imageHeight-1)

			r := camera.GetRay(u, v)
			pixels[j*imageWidth+i] = rayColor(r)
		}
	}

	WritePPM(os.Stdout, pixels, imageWidth, imageHeight)
}
