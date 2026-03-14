package main

import (
	"errors"
	"image"
	"image/color"
	"log"
	"math"
)

const (
	PLANE_RADIUS_START float64    = 2.0
	PLANE_CENTRE_START complex128 = complex(0.0, 0.0)
	TRANSLATE_SPEED    float64    = 1.0
	ZOOM_SPEED         float64    = 2.0
)

type ComplexPlane struct {
	centre complex128
	radius float64
	minX   float64
	maxX   float64
	minY   float64
	maxY   float64
}

func newComplexPlane(centre complex128, radius float64, w int, h int) *ComplexPlane {
	if radius < 0.0 {
		return nil
	}
	cp := ComplexPlane{centre: centre, radius: radius}
	updateComplexPlane(&cp, w, h)
	return &cp
}

func updateComplexPlane(cp *ComplexPlane, w int, h int) {
	var xscale float64
	var yscale float64
	if w < h {
		xscale = 1.0
		yscale = float64(h) / float64(w)
	} else {
		xscale = float64(w) / float64(h)
		yscale = 1.0
	}
	cp.minX = real(cp.centre) - cp.radius*xscale
	cp.maxX = real(cp.centre) + cp.radius*xscale
	cp.minY = imag(cp.centre) - cp.radius*yscale
	cp.maxY = imag(cp.centre) + cp.radius*yscale
}

func complexPoly(z complex128) complex128 {
	// return z*z*z + 1
	// return z
	// n := norm(1 / z)
	// a := arg(1 / z)
	// return complex(math.Exp(n)*math.Cos(a), math.Exp(n)*math.Sin(a))
	return (z - 1.0i) / (z*z - 1.0)
}

func screenToPlaneCoords(i_x int, i_y int, bounds image.Rectangle, cp *ComplexPlane) complex128 {
	n_x := bounds.Max.X - bounds.Min.X
	n_y := bounds.Max.Y - bounds.Min.Y
	re := cp.minX + float64(i_x-bounds.Min.X)/float64(n_x)*(cp.maxX-cp.minX)
	im := cp.minY + float64(i_y-bounds.Min.Y)/float64(n_y)*(cp.maxY-cp.minY)
	return complex(re, im)
}

func complexToRGBA(z complex128) color.RGBA {
	h := arg(z) / (2.0 * math.Pi)
	s := 1.0
	v := math.Abs(math.Mod(math.Log(norm(z)), 1.0))
	p_rgba, err := HSVToRGBA(h, s, v)
	if err != nil {
		log.Fatal(err)
	}
	return *p_rgba
}

// https://gist.github.com/wjkoh/de3395e28f39c6e32d0f47fac76db413
// https://en.wikipedia.org/wiki/HSL_and_HSV#Converting_to_RGB
func HSVToRGBA(h float64, s float64, v float64) (*color.RGBA, error) {
	if h < 0.0 || h > 1.0 {
		return nil, errors.New("hue must be in [0.0, 1.0]")
	}
	if s < 0.0 || s > 1.0 {
		return nil, errors.New("saturation must be in [0.0, 1.0]")
	}
	if v < 0.0 || v > 1.0 {
		return nil, errors.New("lightness must be in [0.0, 1.0]")
	}
	c := v * s
	h_prime := h * 6.0
	x := c * (1 - math.Abs(math.Mod(h_prime, 2.0)-1.0))
	var r, g, b float64
	switch {
	case 0 <= h_prime && h_prime < 1:
		r, g, b = c, x, 0
	case 1 <= h_prime && h_prime < 2:
		r, g, b = x, c, 0
	case 2 <= h_prime && h_prime < 3:
		r, g, b = 0, c, x
	case 3 <= h_prime && h_prime < 4:
		r, g, b = 0, x, c
	case 4 <= h_prime && h_prime < 5:
		r, g, b = x, 0, c
	case 5 <= h_prime && h_prime < 6:
		r, g, b = c, 0, x
	}
	m := v - c
	return &color.RGBA{
		uint8((r + m) * 255),
		uint8((g + m) * 255),
		uint8((b + m) * 255),
		255,
	}, nil
}

func norm(z complex128) float64 {
	return math.Sqrt(real(z)*real(z) + imag(z)*imag(z))
}

// Argument between [0, 2pi)
func arg(z complex128) float64 {
	if real(z) == 0.0 {
		if imag(z) >= 0.0 {
			return math.Pi / 2.0
		} else {
			return 3.0 * math.Pi / 2.0
		}
	}
	theta := math.Atan(imag(z) / real(z))
	if real(z) < 0.0 {
		theta += math.Pi
	} else if imag(z) < 0.0 {
		theta += 2.0 * math.Pi
	}
	return theta
}
