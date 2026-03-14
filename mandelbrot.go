package main

import (
	"image/color"
	"math"
)

const (
	MAX_RADIUS     = 2.0
	ITER_INCREMENT = 50
)

var max_iters = 200

func mandelbrotIterate(z complex128) (int, complex128) {
	z_n := complex(0.0, 0.0)
	for i_iter := 0; i_iter < max_iters; i_iter++ {
		z_n = z_n*z_n + z
		n := math.Sqrt(real(z_n)*real(z_n) + imag(z_n)*imag(z_n))
		if n > MAX_RADIUS {
			return i_iter, z_n
		}
	}
	return max_iters, z_n
}

func mandelbrotRGBA(n_iters int, z_end complex128) color.RGBA {
	if n_iters == max_iters {
		return color.RGBA{0x00, 0x00, 0x00, 0xff}
	}
	// n := math.Sqrt(real(z_end)*real(z_end) + imag(z_end)*imag(z_end))
	// b := uint8(math.Round(math.Min(255, 255*math.Exp(-(n-MAX_RADIUS)))))
	b := uint8(math.Round(float64(n_iters) / float64(max_iters) * float64(255)))
	// var b uint8 = 255
	rgba := color.RGBA{0x00, 0x00, b, 0xff}
	// rgba := complexToRGBA(z_end)
	return rgba
}

func increaseIters() {
	max_iters += ITER_INCREMENT
}

func decreaseIters() {
	max_iters -= ITER_INCREMENT
}
