package world

import (
	"math"
	"math/rand"
)

// Noise generates deterministic 2D Perlin noise from a seed.
type Noise struct {
	perm [512]int
}

func NewNoise(seed int64) *Noise {
	rng := rand.New(rand.NewSource(seed))
	p := rng.Perm(256)
	var n Noise
	for i := 0; i < 256; i++ {
		n.perm[i] = p[i]
		n.perm[i+256] = p[i]
	}
	return &n
}

func fade(t float64) float64 {
	return t * t * t * (t*(t*6-15) + 10)
}

func lerp(a, b, t float64) float64 {
	return a + t*(b-a)
}

func grad(hash int, x, y float64) float64 {
	switch hash & 7 {
	case 0:
		return x + y
	case 1:
		return -x + y
	case 2:
		return x - y
	case 3:
		return -x - y
	case 4:
		return x
	case 5:
		return -x
	case 6:
		return y
	default:
		return -y
	}
}

// Noise2D returns a value roughly in [-1, 1].
func (n *Noise) Noise2D(x, y float64) float64 {
	xi := int(math.Floor(x))
	yi := int(math.Floor(y))
	xf := x - math.Floor(x)
	yf := y - math.Floor(y)

	X := xi & 255
	Y := yi & 255

	u := fade(xf)
	v := fade(yf)

	aa := n.perm[n.perm[X]+Y]
	ab := n.perm[n.perm[X]+Y+1]
	ba := n.perm[n.perm[X+1]+Y]
	bb := n.perm[n.perm[X+1]+Y+1]

	x1 := lerp(grad(aa, xf, yf), grad(ba, xf-1, yf), u)
	x2 := lerp(grad(ab, xf, yf-1), grad(bb, xf-1, yf-1), u)
	return lerp(x1, x2, v)
}

// FBM returns multi-octave fractal noise normalized to [0, 1].
func (n *Noise) FBM(x, y float64, octaves int) float64 {
	total := 0.0
	amp := 1.0
	freq := 1.0
	maxAmp := 0.0

	for i := 0; i < octaves; i++ {
		total += n.Noise2D(x*freq, y*freq) * amp
		maxAmp += amp
		amp *= 0.5
		freq *= 2.0
	}

	val := (total/maxAmp + 1.0) * 0.5
	if val < 0 {
		return 0
	}
	if val > 1 {
		return 1
	}
	return val
}
