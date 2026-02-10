package scene

import (
	"gorays/color"
	"gorays/core"
	"gorays/vec3"
	"math"
)

type Scene struct {
	World       core.Hittable
	Environment Environment
	Lights      []*Rect
}

type Environment interface {
	EmitColor(r core.Ray) color.Color
}

// SunEnvironment is implemented by environments that provide a distinct sun
// component which can be sampled explicitly by the integrator.
type SunEnvironment interface {
	Environment
	SunInfo() (SunInfo, bool)
}

// SunInfo describes a directional "sun" contribution in the environment.
type SunInfo struct {
	Direction     vec3.Vec3   // direction *toward* the sun
	AngularRadius float64     // sun disc radius in radians
	Intensity     float64     // radiance multiplier
	Color         color.Color // sun tint
}

func BlackEnvironment() Environment {
	return blackEnvironment{}
}

type blackEnvironment struct{}

func (b blackEnvironment) EmitColor(r core.Ray) color.Color {
	return color.New(0, 0, 0)
}

func SkyEnvironment() Environment {
	return NewSkyEnvironment(DefaultSkyOptions())
}

// SkyOptions configures the analytic sky gradient and optional sun.
type SkyOptions struct {
	// ZenithColor is the sky color straight up.
	ZenithColor color.Color
	// HorizonColor is the sky color near the horizon.
	HorizonColor color.Color
	// SkyIntensity scales the entire sky (gradient + sun). Default 1.
	SkyIntensity float64

	// SunEnabled toggles adding a sun disc / glow.
	SunEnabled bool
	// SunDirection is the direction *toward* the sun in world space.
	// (Ray directions that align with this will see the sun.)
	SunDirection vec3.Vec3
	// SunColor is the sun radiance tint.
	SunColor color.Color
	// SunIntensity scales sun contribution (radiance multiplier).
	SunIntensity float64
	// SunAngularRadius is the sun disc radius in radians (e.g. ~0.0047 rad ≈ 0.27°).
	SunAngularRadius float64
	// SunSoftness is the edge softness in radians (0 = sharp edge). Typical: ~10–30% of SunAngularRadius.
	SunSoftness float64
	// SunGlowEnabled adds a soft halo around the sun disc.
	SunGlowEnabled bool
	// SunGlowIntensity scales the halo contribution relative to the disc.
	SunGlowIntensity float64
	// SunGlowSize scales the glow radius relative to SunAngularRadius (e.g. 8 means 8x bigger).
	SunGlowSize float64
	// SunGlowFalloff controls how concentrated the glow is (higher = tighter).
	SunGlowFalloff float64
}

func DefaultSkyOptions() SkyOptions {
	return SkyOptions{
		ZenithColor:  color.New(0.5, 0.7, 1.0),
		HorizonColor: color.New(1.0, 1.0, 1.0),
		SkyIntensity: 1.0,
		SunEnabled:   false,
		SunDirection: vec3.New(0, 1, 0),
		SunColor:     color.New(1.0, 1.0, 0.95),
		SunIntensity: 10.0,
		// ~0.27 degrees:
		SunAngularRadius: 0.27 * math.Pi / 180.0,
		SunSoftness:      0.0,
		SunGlowEnabled:   true,
		SunGlowIntensity: 0.20,
		SunGlowSize:      10.0,
		SunGlowFalloff:   6.0,
	}
}

// OutdoorDayOptions returns optimized settings for outdoor scenes with clear shadows.
// Very strong sun intensity creates dramatic directional lighting and sharp shadows.
// Sky is kept low to prevent washing out the shadows.
func OutdoorDayOptions() SkyOptions {
	return SkyOptions{
		// Sky gradient
		ZenithColor:  color.New(0.3, 0.5, 0.9),   // Deep blue sky
		HorizonColor: color.New(0.5, 0.7, 1.0),   // Lighter blue horizon
		SkyIntensity: 0.3,                        // Very low ambient light for strong shadows

		// Sun configuration
		SunEnabled:       true,
		SunDirection:     vec3.New(0.3, 0.6, 0.7).Normalize(), // Afternoon sun angle
		SunColor:         color.New(1.0, 0.95, 0.8),           // Warm white
		SunIntensity:     150.0,                               // Very bright for clear shadows
		SunAngularRadius: 0.7 * math.Pi / 180.0,               // 0.7° (visible disc)
		SunSoftness:      0.0,

		// Visible glow
		SunGlowEnabled:   true,
		SunGlowIntensity: 0.25,
		SunGlowSize:      8.0,
		SunGlowFalloff:   4.0,
	}
}

// SoftDayOptions returns settings for softer, more diffuse outdoor lighting.
// Lower sun:sky ratio (10:1) creates gentler shadows, like an overcast day.
func SoftDayOptions() SkyOptions {
	return SkyOptions{
		// Brighter, softer sky
		ZenithColor:  color.New(0.4, 0.6, 0.95),
		HorizonColor: color.New(0.6, 0.75, 1.0),
		SkyIntensity: 1.2,

		// Softer sun
		SunEnabled:       true,
		SunDirection:     vec3.New(0.3, 0.6, 0.7).Normalize(),
		SunColor:         color.New(1.0, 0.98, 0.9),
		SunIntensity:     12.0,                      // 10:1 ratio
		SunAngularRadius: 0.5 * math.Pi / 180.0,
		SunSoftness:      0.0,

		SunGlowEnabled:   true,
		SunGlowIntensity: 0.2,
		SunGlowSize:      5.0,
		SunGlowFalloff:   3.0,
	}
}

// SunsetOptions returns settings for golden hour/sunset lighting.
// Warm colors and lower sun angle create dramatic, long shadows.
func SunsetOptions() SkyOptions {
	return SkyOptions{
		// Warm sunset gradient
		ZenithColor:  color.New(0.2, 0.3, 0.6),   // Deep blue
		HorizonColor: color.New(1.0, 0.6, 0.3),   // Orange horizon
		SkyIntensity: 0.4,

		// Low, warm sun
		SunEnabled:       true,
		SunDirection:     vec3.New(0.7, 0.2, 0.5).Normalize(), // Low angle
		SunColor:         color.New(1.0, 0.7, 0.4),            // Orange-red
		SunIntensity:     18.0,
		SunAngularRadius: 0.5 * math.Pi / 180.0,
		SunSoftness:      0.0,

		// Larger glow for sunset atmosphere
		SunGlowEnabled:   true,
		SunGlowIntensity: 0.3,
		SunGlowSize:      8.0,
		SunGlowFalloff:   2.0,
	}
}

// NewSkyEnvironment creates a sky environment using the provided options.
// If opts is the zero value, you'll get a black-ish sky; prefer DefaultSkyOptions().
func NewSkyEnvironment(opts SkyOptions) Environment {
	if opts.SkyIntensity <= 0 {
		opts.SkyIntensity = 1.0
	}
	// Normalize the direction if the user enabled the sun.
	if opts.SunEnabled {
		if opts.SunDirection.LengthSquared() < 1e-12 {
			opts.SunDirection = vec3.New(0, 1, 0)
		}
		opts.SunDirection = opts.SunDirection.Normalize()
		if opts.SunAngularRadius <= 0 {
			opts.SunAngularRadius = 0.27 * math.Pi / 180.0
		}
		if opts.SunIntensity <= 0 {
			opts.SunIntensity = 10.0
		}
		if opts.SunSoftness < 0 {
			opts.SunSoftness = 0
		}
		if opts.SunGlowIntensity < 0 {
			opts.SunGlowIntensity = 0
		}
		if opts.SunGlowSize <= 0 {
			opts.SunGlowSize = 10.0
		}
		if opts.SunGlowFalloff <= 0 {
			opts.SunGlowFalloff = 6.0
		}
	}
	return skyEnvironment{opts: opts}
}

// SkyEnvironmentWithSun is a convenience constructor for a gradient sky + adjustable sun.
func SkyEnvironmentWithSun(
	sunDirection vec3.Vec3,
	angularRadiusDegrees float64,
	intensity float64,
	sunColor color.Color,
) Environment {
	opts := DefaultSkyOptions()
	opts.SunEnabled = true
	opts.SunDirection = sunDirection
	opts.SunAngularRadius = angularRadiusDegrees * math.Pi / 180.0
	opts.SunIntensity = intensity
	opts.SunColor = sunColor
	// A little softness looks nicer and avoids aliasing.
	opts.SunSoftness = 0.15 * opts.SunAngularRadius
	return NewSkyEnvironment(opts)
}

type skyEnvironment struct {
	opts SkyOptions
}

// SunInfo exposes the sun parameters for this sky, if enabled.
func (s skyEnvironment) SunInfo() (SunInfo, bool) {
	if !s.opts.SunEnabled {
		return SunInfo{}, false
	}
	return SunInfo{
		Direction:     s.opts.SunDirection,
		AngularRadius: s.opts.SunAngularRadius,
		Intensity:     s.opts.SunIntensity,
		Color:         s.opts.SunColor,
	}, true
}

func (s skyEnvironment) EmitColor(r core.Ray) color.Color {
	unitDirection := r.Direction.Normalize()
	t := 0.5 * (unitDirection.Y + 1.0)

	// Base gradient
	sky := s.opts.HorizonColor.MulScalar(1.0 - t).Add(s.opts.ZenithColor.MulScalar(t))

	// Optional sun disc / glow
	if s.opts.SunEnabled {
		mu := unitDirection.Dot(s.opts.SunDirection) // cos(angle to sun)
		cosR := math.Cos(s.opts.SunAngularRadius)

		// Edge softness (in terms of cosine threshold)
		soft := s.opts.SunSoftness
		if soft == 0 {
			// default: small soft edge, avoids jaggies
			soft = 0.10 * s.opts.SunAngularRadius
		}
		cosRSoft := math.Cos(s.opts.SunAngularRadius + soft)

		// mu near 1 means we're looking at the sun
		disc := smoothstep(cosRSoft, cosR, mu)
		if disc > 0 {
			sky = sky.Add(s.opts.SunColor.MulScalar(s.opts.SunIntensity * disc))
		}

		// Soft halo around the sun to make it look nicer.
		if s.opts.SunGlowEnabled && s.opts.SunGlowIntensity > 0 {
			glowRadius := s.opts.SunAngularRadius * s.opts.SunGlowSize
			cosG := math.Cos(glowRadius)

			// 0 at the glow edge, 1 near center
			g := clamp((mu-cosG)/(1.0-cosG), 0, 1)
			glow := math.Pow(g, s.opts.SunGlowFalloff) * (1.0 - disc)
			if glow > 0 {
				sky = sky.Add(s.opts.SunColor.MulScalar(s.opts.SunIntensity * s.opts.SunGlowIntensity * glow))
			}
		}
	}

	return sky.MulScalar(s.opts.SkyIntensity)
}

func clamp(x, lo, hi float64) float64 {
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}

// smoothstep maps x from [edge0, edge1] to a smooth 0..1 transition.
func smoothstep(edge0, edge1, x float64) float64 {
	if edge0 == edge1 {
		if x < edge0 {
			return 0
		}
		return 1
	}
	t := clamp((x-edge0)/(edge1-edge0), 0, 1)
	return t * t * (3 - 2*t)
}

// NewScene creates a new scene from objects, automatically extracting lights
// and building the world BVH. If env is nil, uses BlackEnvironment.
func NewScene(objects []core.Hittable, env Environment) Scene {
	world := core.NewWorld(objects)

	var lights []*Rect
	for _, obj := range objects {
		if r, ok := obj.(*Rect); ok {
			if r.Material.IsEmissive() {
				lights = append(lights, r)
			}
		}
	}

	if env == nil {
		env = BlackEnvironment()
	}

	return Scene{
		World:       world,
		Environment: env,
		Lights:      lights,
	}
}
