package render

import (
	"fmt"
	"gorays/color"
	"io"
)

func clamp(x, min, max float64) float64 {
	if x < min {
		return min
	}
	if x > max {
		return max
	}
	return x
}

// write pixels to ppm file
func WritePPM(w io.Writer, pixels []color.Color, width, height int) error {
	_, err := fmt.Fprintf(w, "P3\n%d %d\n255\n", width, height)
	if err != nil {
		return err
	}

	for j := height - 1; j >= 0; j-- {
		for i := 0; i < width; i++ {
			c := pixels[j*width+i]

			r := int(255.999 * clamp(c.X, 0.0, 1.0))
			g := int(255.999 * clamp(c.Y, 0.0, 1.0))
			b := int(255.999 * clamp(c.Z, 0.0, 1.0))

			_, err := fmt.Fprintf(w, "%d %d %d\n", r, g, b)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
