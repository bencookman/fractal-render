package main

import (
	"image"
	"image/color"
	"log"
	"os"

	"golang.org/x/exp/shiny/driver"
	"golang.org/x/exp/shiny/screen"
	"golang.org/x/mobile/event/key"
	"golang.org/x/mobile/event/lifecycle"
	"golang.org/x/mobile/event/paint"
	"golang.org/x/mobile/event/size"
)

const (
	START_WINDOW_WIDTH  int        = 1000
	START_WINDOW_HEIGHT int        = 1000
	WINDOW_TITLE        string     = "Fractal Render"
	PLANE_RADIUS_START  float64    = 2.0
	PLANE_CENTRE_START  complex128 = complex(0.0, 0.0)
	TRANSLATE_SPEED     float64    = 1.0
	ZOOM_SPEED          float64    = 2.0
)

var PLANE_MOVE_KEYS = []key.Code{
	key.CodeLeftArrow,
	key.CodeRightArrow,
	key.CodeUpArrow,
	key.CodeDownArrow,
	key.CodePageUp,
	key.CodePageDown,
}

func main() {
	// Create complex plane
	cp := newComplexPlane(PLANE_CENTRE_START, PLANE_RADIUS_START, START_WINDOW_WIDTH, START_WINDOW_HEIGHT)

	// Create and operate window
	driver.Main(func(scr screen.Screen) {
		window, err := scr.NewWindow(&screen.NewWindowOptions{
			Title:  WINDOW_TITLE,
			Width:  START_WINDOW_WIDTH,
			Height: START_WINDOW_HEIGHT,
		})
		if err != nil {
			log.Fatal(err)
		}
		defer window.Release()

		// Event loop
		var sz size.Event
		for i_event := 0; true; i_event++ {
			switch ev := window.NextEvent().(type) {
			case lifecycle.Event:
				if ev.To == lifecycle.StageDead {
					return
				}
			case key.Event:
				manageKeys(ev, window, scr, sz, cp)
			case error:
				log.Print(ev)
			case size.Event:
				sz = ev
				updateComplexPlane(cp, sz.WidthPx, sz.HeightPx)
			case paint.Event:
				drawFrame(window, scr, sz, cp)
			}
		}
	})
}

func manageKeys(ev key.Event, window screen.Window, scr screen.Screen, sz size.Event, cp *ComplexPlane) {
	if ev.Direction == key.DirNone || ev.Direction == key.DirRelease {
		return
	}
	switch ev.Code {
	case key.CodeEscape:
		window.Release()
		os.Exit(0)
	case key.CodeLeftArrow:
		cp.centre -= complex(TRANSLATE_SPEED*cp.radius, 0.0)
		updateComplexPlane(cp, sz.WidthPx, sz.HeightPx)
		drawFrame(window, scr, sz, cp)
	case key.CodeRightArrow:
		cp.centre += complex(TRANSLATE_SPEED*cp.radius, 0.0)
		updateComplexPlane(cp, sz.WidthPx, sz.HeightPx)
		drawFrame(window, scr, sz, cp)
	case key.CodeUpArrow:
		cp.centre -= complex(0.0, TRANSLATE_SPEED*cp.radius)
		updateComplexPlane(cp, sz.WidthPx, sz.HeightPx)
		drawFrame(window, scr, sz, cp)
	case key.CodeDownArrow:
		cp.centre += complex(0.0, TRANSLATE_SPEED*cp.radius)
		updateComplexPlane(cp, sz.WidthPx, sz.HeightPx)
		drawFrame(window, scr, sz, cp)
	case key.CodePageUp:
		cp.radius /= ZOOM_SPEED
		updateComplexPlane(cp, sz.WidthPx, sz.HeightPx)
		drawFrame(window, scr, sz, cp)
	case key.CodePageDown:
		cp.radius *= ZOOM_SPEED
		updateComplexPlane(cp, sz.WidthPx, sz.HeightPx)
		drawFrame(window, scr, sz, cp)
	case key.CodeHome:
		cp = newComplexPlane(PLANE_CENTRE_START, PLANE_RADIUS_START, START_WINDOW_WIDTH, START_WINDOW_HEIGHT)
		drawFrame(window, scr, sz, cp)
	}
}

func drawFrame(window screen.Window, scr screen.Screen, sz size.Event, cp *ComplexPlane) {
	// Default to white screen
	window.Fill(sz.Bounds(), color.Black, screen.Src)

	// Create and fill image buffer
	size0 := image.Point{sz.Bounds().Max.X, sz.Bounds().Max.Y}
	img_buf, err := scr.NewBuffer(size0)
	if err != nil {
		log.Fatal(err)
	}
	defer img_buf.Release()
	fillImage(img_buf.RGBA(), cp)

	// Create from buffer and draw it
	t0, err := scr.NewTexture(size0)
	if err != nil {
		log.Fatal(err)
	}
	defer t0.Release()
	t0.Upload(image.Point{}, img_buf, img_buf.Bounds())
	window.Copy(image.Point{}, t0, t0.Bounds(), screen.Over, nil)

	// Show frame
	window.Publish()
}

func fillImage(pix_buf *image.RGBA, cp *ComplexPlane) {
	bounds := pix_buf.Bounds()
	for i_y := bounds.Min.Y; i_y < bounds.Max.Y; i_y++ {
		for i_x := bounds.Min.X; i_x < bounds.Max.X; i_x++ {
			z := screenToPlaneCoords(i_x, i_y, bounds, cp)
			rgba := rgbaFromComplex(z)
			pix_buf.SetRGBA(i_x, i_y, rgba)
		}
	}
}

// Render behaviour determined by this function
func rgbaFromComplex(z complex128) color.RGBA {
	n_iters, z_end := mandelbrotIterate(z)
	rgba := mandelbrotRGBA(n_iters, z_end)
	// z_out := complexPoly(z)
	// rgba := complexToRGBA(z_out)
	return rgba

}
