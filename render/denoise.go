package render

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"gorays/color"
	"gorays/vec3"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
)

// DenoiseMethod selects the denoising algorithm.
type DenoiseMethod int

const (
	DenoiseBilateral DenoiseMethod = iota
	DenoiseATrous
)

// DenoiseOptions holds parameters for denoising algorithms.
type DenoiseOptions struct {
	Method DenoiseMethod

	// Bilateral filter parameters
	SpatialSigma float64 // spatial falloff (pixel distance), default 3.0
	RangeSigma   float64 // color similarity falloff, default 0.3

	// A-trous wavelet filter parameters
	ColorSigma float64 // edge-stopping color threshold, default 0.25
	NumLevels  int     // number of wavelet levels (step sizes 1,2,4,...), default 5

	// Optional G-buffers for guided filtering (normals + albedo).
	// When set, the a-trous filter uses normal and albedo edge-stopping in
	// addition to color, producing much better boundary preservation.
	GBuf *GBuffers
}

// DefaultBilateralOptions returns default options for bilateral filtering.
func DefaultBilateralOptions() DenoiseOptions {
	return DenoiseOptions{
		Method:       DenoiseBilateral,
		SpatialSigma: 1.5, // small radius: removes local speckle without large-scale blur
		RangeSigma:   0.2,
	}
}

// DefaultATrousOptions returns default options for A-trous wavelet filtering.
func DefaultATrousOptions() DenoiseOptions {
	return DenoiseOptions{
		Method:     DenoiseATrous,
		ColorSigma: 0.2, // tight: stops at illumination variation (shadows, reflections)
		NumLevels:  3,   // 3 levels (step=1,2,4): removes grain without cumulative shadow erosion
	}
}

// Denoise applies the selected denoising algorithm to the pixel buffer.
// Returns a new pixel slice without modifying the input.
func Denoise(pixels []color.Color, width, height int, opts DenoiseOptions) []color.Color {
	switch opts.Method {
	case DenoiseATrous:
		return denoiseATrous(pixels, width, height, opts)
	default:
		return denoiseBilateral(pixels, width, height, opts)
	}
}

func pixelAt(pixels []color.Color, width, height, x, y int) color.Color {
	if x < 0 {
		x = 0
	}
	if x >= width {
		x = width - 1
	}
	if y < 0 {
		y = 0
	}
	if y >= height {
		y = height - 1
	}
	return pixels[y*width+x]
}

func colorDistSq(a, b color.Color) float64 {
	dr := a.X - b.X
	dg := a.Y - b.Y
	db := a.Z - b.Z
	return dr*dr + dg*dg + db*db
}

func denoiseBilateral(pixels []color.Color, width, height int, opts DenoiseOptions) []color.Color {
	out := make([]color.Color, len(pixels))
	radius := int(math.Ceil(2.0 * opts.SpatialSigma))
	spatialDenom := -1.0 / (2.0 * opts.SpatialSigma * opts.SpatialSigma)
	rangeDenom := -1.0 / (2.0 * opts.RangeSigma * opts.RangeSigma)

	var wg sync.WaitGroup
	rowCh := make(chan int, height)
	for i := 0; i < runtime.NumCPU(); i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for y := range rowCh {
				for x := 0; x < width; x++ {
					center := pixels[y*width+x]
					var sumR, sumG, sumB, sumWeight float64

					for dy := -radius; dy <= radius; dy++ {
						for dx := -radius; dx <= radius; dx++ {
							neighbor := pixelAt(pixels, width, height, x+dx, y+dy)
							spatialW := math.Exp(float64(dx*dx+dy*dy) * spatialDenom)
							rangeW := math.Exp(colorDistSq(center, neighbor) * rangeDenom)
							w := spatialW * rangeW
							sumR += neighbor.X * w
							sumG += neighbor.Y * w
							sumB += neighbor.Z * w
							sumWeight += w
						}
					}
					inv := 1.0 / sumWeight
					out[y*width+x] = color.Color{X: sumR * inv, Y: sumG * inv, Z: sumB * inv}
				}
			}
		}()
	}
	for y := 0; y < height; y++ {
		rowCh <- y
	}
	close(rowCh)
	wg.Wait()
	return out
}

// denoiseATrous applies an A-trous (à trous) wavelet filter with edge-stopping.
//
// Without G-buffers: color-only edge stopping. Works, but can't distinguish
// noise from genuine color variation — will still blur softly across boundaries.
//
// With G-buffers: joint filtering using normals and albedo as primary edge guides.
// Normal weight (dot^32) stops filtering across any geometry boundary. Albedo
// weight (tight sigma) stops filtering across material boundaries. Color sigma is
// then relaxed, letting MC noise be smoothed while real edges are preserved.
func denoiseATrous(pixels []color.Color, width, height int, opts DenoiseOptions) []color.Color {
	// 1D B-spline kernel: [1/16, 1/4, 3/8, 1/4, 1/16]
	kernel := [5]float64{0.0625, 0.25, 0.375, 0.25, 0.0625}

	numLevels := opts.NumLevels
	if numLevels <= 0 {
		numLevels = 5
	}

	colorSigma2 := opts.ColorSigma * opts.ColorSigma
	if colorSigma2 <= 0 {
		colorSigma2 = 0.0625
	}

	// Albedo sigma² for G-buffer guided mode (albedo is noise-free, so tight sigma).
	const albedoSigma2 = 0.01 // sigma_a = 0.1

	current := make([]color.Color, len(pixels))
	copy(current, pixels)
	next := make([]color.Color, len(pixels))

	for level := 0; level < numLevels; level++ {
		step := 1 << level // 1, 2, 4, 8, 16

		var wg sync.WaitGroup
		rowCh := make(chan int, height)
		for i := 0; i < runtime.NumCPU(); i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for y := range rowCh {
					for x := 0; x < width; x++ {
						center := current[y*width+x]
						var sumR, sumG, sumB, sumW float64

						for ky := 0; ky < 5; ky++ {
							for kx := 0; kx < 5; kx++ {
								nx := x + (kx-2)*step
								ny := y + (ky-2)*step
								neighbor := pixelAt(current, width, height, nx, ny)

								spatialW := kernel[ky] * kernel[kx]
								colorW := math.Exp(-colorDistSq(center, neighbor) / colorSigma2)

								w := spatialW * colorW

								if opts.GBuf != nil {
									// Normal edge-stopping: dot(nc, nn)^32
									// Goes to ~0 at any geometry boundary (>~15° angle).
									nc := opts.GBuf.normalAt(x, y)
									nn := opts.GBuf.normalAt(nx, ny)
									dot := nc.Dot(nn)
									if dot < 0 {
										dot = 0
									}
									normalW := math.Pow(dot, 32)

									// Albedo edge-stopping: catches material boundaries
									// even when noisy colors happen to be similar.
									ac := opts.GBuf.albedoAt(x, y)
									an := opts.GBuf.albedoAt(nx, ny)
									albedoW := math.Exp(-colorDistSq(ac, an) / albedoSigma2)

									w *= normalW * albedoW
								}

								sumR += neighbor.X * w
								sumG += neighbor.Y * w
								sumB += neighbor.Z * w
								sumW += w
							}
						}

						inv := 1.0 / sumW
						next[y*width+x] = color.Color{X: sumR * inv, Y: sumG * inv, Z: sumB * inv}
					}
				}
			}()
		}
		for y := 0; y < height; y++ {
			rowCh <- y
		}
		close(rowCh)
		wg.Wait()

		current, next = next, current
	}

	return current
}

// DenoiseOIDN denoises using Intel Open Image Denoise via the oidnDenoise CLI.
// Requires oidnDenoise to be installed and available on PATH.
// Download: https://www.openimagedenoise.org/downloads.html
//
// Pixels should be gamma-corrected LDR values in [0,1] (as stored by the renderer).
// If gbuf is non-nil, albedo and normal AOVs are passed for better edge preservation.
func DenoiseOIDN(pixels []color.Color, width, height int, gbuf *GBuffers) ([]color.Color, error) {
	oidnPath, err := exec.LookPath("oidnDenoise")
	if err != nil {
		return nil, fmt.Errorf("oidnDenoise not found in PATH — install OIDN from https://www.openimagedenoise.org/downloads.html and add its bin/ directory to PATH")
	}

	tmpDir, err := os.MkdirTemp("", "gorays-oidn-*")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	colorPath := filepath.Join(tmpDir, "color.pfm")
	outputPath := filepath.Join(tmpDir, "output.pfm")
	if err := writePFM(colorPath, pixels, width, height); err != nil {
		return nil, fmt.Errorf("failed to write color PFM: %w", err)
	}

	args := []string{"-ldr", colorPath, "-o", outputPath}

	if gbuf != nil {
		albedoPath := filepath.Join(tmpDir, "albedo.pfm")
		normalPath := filepath.Join(tmpDir, "normal.pfm")
		if err := writePFM(albedoPath, gbuf.Albedos, width, height); err != nil {
			return nil, fmt.Errorf("failed to write albedo PFM: %w", err)
		}
		if err := writeVec3PFM(normalPath, gbuf.Normals, width, height); err != nil {
			return nil, fmt.Errorf("failed to write normal PFM: %w", err)
		}
		args = append(args, "-alb", albedoPath, "-nrm", normalPath)
	}

	out, err := exec.Command(oidnPath, args...).CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("oidnDenoise failed: %w\n%s", err, strings.TrimSpace(string(out)))
	}

	return readPFM(outputPath, width, height)
}

// writePFM writes a color.Color slice as a Portable Float Map (PFM) file.
// PFM stores rows bottom-to-top; our pixels are top-to-bottom, so rows are reversed.
func writePFM(path string, pixels []color.Color, width, height int) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	fmt.Fprintf(f, "PF\n%d %d\n-1.0\n", width, height)

	buf := make([]byte, 4)
	for y := height - 1; y >= 0; y-- {
		for x := 0; x < width; x++ {
			p := pixels[y*width+x]
			for _, v := range [3]float32{float32(p.X), float32(p.Y), float32(p.Z)} {
				binary.LittleEndian.PutUint32(buf, math.Float32bits(v))
				f.Write(buf)
			}
		}
	}
	return nil
}

// writeVec3PFM writes a vec3.Vec3 slice (normals) as a PFM file.
func writeVec3PFM(path string, vecs []vec3.Vec3, width, height int) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	fmt.Fprintf(f, "PF\n%d %d\n-1.0\n", width, height)

	buf := make([]byte, 4)
	for y := height - 1; y >= 0; y-- {
		for x := 0; x < width; x++ {
			v := vecs[y*width+x]
			for _, c := range [3]float32{float32(v.X), float32(v.Y), float32(v.Z)} {
				binary.LittleEndian.PutUint32(buf, math.Float32bits(c))
				f.Write(buf)
			}
		}
	}
	return nil
}

// readPFM reads a PFM file and returns a color.Color slice in top-to-bottom order.
func readPFM(path string, width, height int) ([]color.Color, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)

	// Line 1: magic "PF" (color) or "Pf" (grayscale)
	if !scanner.Scan() {
		return nil, fmt.Errorf("PFM: missing magic line")
	}
	if scanner.Text() != "PF" {
		return nil, fmt.Errorf("PFM: expected 'PF', got %q", scanner.Text())
	}

	// Line 2: width height
	if !scanner.Scan() {
		return nil, fmt.Errorf("PFM: missing dimensions")
	}
	parts := strings.Fields(scanner.Text())
	if len(parts) != 2 {
		return nil, fmt.Errorf("PFM: bad dimensions line %q", scanner.Text())
	}
	w, err1 := strconv.Atoi(parts[0])
	h, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || w != width || h != height {
		return nil, fmt.Errorf("PFM: dimensions mismatch (got %dx%d, expected %dx%d)", w, h, width, height)
	}

	// Line 3: scale / endianness (negative = little-endian)
	if !scanner.Scan() {
		return nil, fmt.Errorf("PFM: missing scale line")
	}

	// Skip past the newline after the header — scanner consumed it, raw bytes follow
	// Re-open for binary reading after determining header byte offset.
	f.Seek(0, 0)
	header := fmt.Sprintf("PF\n%d %d\n%s\n", w, h, scanner.Text())
	headerLen := int64(len(header))
	if _, err := f.Seek(headerLen, 0); err != nil {
		return nil, fmt.Errorf("PFM: seek failed: %w", err)
	}

	pixels := make([]color.Color, width*height)
	buf := make([]byte, 4)
	// PFM rows are bottom-to-top; read them back into top-to-bottom order
	for y := height - 1; y >= 0; y-- {
		for x := 0; x < width; x++ {
			var rgb [3]float32
			for i := range rgb {
				if _, err := f.Read(buf); err != nil {
					return nil, fmt.Errorf("PFM: read error at (%d,%d): %w", x, y, err)
				}
				bits := binary.LittleEndian.Uint32(buf)
				rgb[i] = math.Float32frombits(bits)
			}
			pixels[y*width+x] = color.Color{X: float64(rgb[0]), Y: float64(rgb[1]), Z: float64(rgb[2])}
		}
	}
	return pixels, nil
}
