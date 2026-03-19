package main

import (
	"image/color"
	"math"
)

type MandelbrotVars struct {
	cp            *ComplexPlane
	maxRadius     float64
	iterIncrement int
	maxIters      int
}

func newMandelbrotVars(cp *ComplexPlane, maxIters int) *MandelbrotVars {
	return &MandelbrotVars{cp: cp, maxRadius: 2.0, iterIncrement: 50, maxIters: maxIters}
}

var mv MandelbrotVars = *newMandelbrotVars(newComplexPlane(PLANE_CENTRE_START, PLANE_RADIUS_START, START_WINDOW_WIDTH, START_WINDOW_HEIGHT), 200)

func mandelbrotIterate(z complex128) (int, complex128) {
	z_n := complex(0.0, 0.0)
	for i_iter := 0; i_iter < mv.maxIters; i_iter++ {
		z_n = z_n*z_n + z
		n := math.Sqrt(real(z_n)*real(z_n) + imag(z_n)*imag(z_n))
		if n > mv.maxRadius {
			return i_iter, z_n
		}
	}
	return mv.maxIters, z_n
}

func mandelbrotRGBA(z complex128, n_iters int, z_end complex128) color.RGBA {
	r := norm(z - mv.cp.centre)
	if r < mv.cp.radius/60.0 {
		return color.RGBA{0xff, 0x00, 0x00, 0xff}
	}
	if n_iters == mv.maxIters {
		return color.RGBA{0x00, 0x00, 0x00, 0xff}
	}
	// n := math.Sqrt(real(z_end)*real(z_end) + imag(z_end)*imag(z_end))
	// b := uint8(math.Round(math.Min(255, 255*math.Exp(-(n-MAX_RADIUS)))))
	b := uint8(math.Round(float64(n_iters) / float64(mv.maxIters) * float64(255)))
	// var b uint8 = 255
	rgba := color.RGBA{0x00, b, 0x00, 0xff}
	// rgba := complexToRGBA(z_end)
	return rgba
}

func increaseMandelbrotIters() {
	mv.maxIters += mv.iterIncrement
}

func decreaseMandebrotIters() {
	mv.maxIters -= mv.iterIncrement
}

type JuliaVars struct {
	cp            *ComplexPlane
	c             complex128
	maxRadius     float64
	iterIncrement int
	maxIters      int
}

func newJuliaVars(cp *ComplexPlane, c complex128, maxIters int) *JuliaVars {
	return &JuliaVars{cp: cp, c: c, maxRadius: 2.0, iterIncrement: 25, maxIters: maxIters}
}

var jv JuliaVars = *newJuliaVars(newComplexPlane(PLANE_CENTRE_START, PLANE_RADIUS_START, START_WINDOW_WIDTH, START_WINDOW_HEIGHT), complex(0.0, 0.8), 100)

func juliaIterate(z complex128) (int, complex128) {
	z_n := z
	for i_iter := 0; i_iter < jv.maxIters; i_iter++ {
		z_n = z_n*z_n + jv.c
		n := math.Sqrt(real(z_n)*real(z_n) + imag(z_n)*imag(z_n))
		if n > mv.maxRadius {
			return i_iter, z_n
		}
	}
	return jv.maxIters, z_n
}

func juliaRGBA(n_iters int, z_end complex128) color.RGBA {
	if n_iters == jv.maxIters {
		return color.RGBA{0x00, 0x00, 0x00, 0xff}
	}
	// n := math.Sqrt(real(z_end)*real(z_end) + imag(z_end)*imag(z_end))
	// b := uint8(math.Round(math.Min(255, 255*math.Exp(-(n-MAX_RADIUS)))))
	b := uint8(math.Round(float64(n_iters) / float64(jv.maxIters) * float64(255)))
	// var b uint8 = 255
	rgba := color.RGBA{0x00, 0x00, b, 0xff}
	// rgba := complexToRGBA(z_end)
	return rgba
}

func increaseJuliaIters() {
	jv.maxIters += jv.iterIncrement
}

func decreaseJuliaIters() {
	jv.maxIters -= jv.iterIncrement
}
