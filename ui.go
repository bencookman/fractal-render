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
	START_WINDOW_WIDTH  int    = 1000
	START_WINDOW_HEIGHT int    = 1000
	WINDOW_TITLE        string = "Fractal Render"
)

var (
	key_move_left  = key.CodeA
	key_move_right = key.CodeD
	key_move_up    = key.CodeW
	key_move_down  = key.CodeS
	key_zoom_in    = key.CodeQ
	key_zoom_out   = key.CodeE

	key_home = key.CodeH

	key_increase_iters = key.CodeEqualSign
	key_decrease_iters = key.CodeHyphenMinus
)

var plane_move_keys = []key.Code{
	key_move_left,
	key_move_right,
	key_move_up,
	key_move_down,
	key_zoom_in,
	key_zoom_out,
}

func operateWindow(cp *ComplexPlane) {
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
					window.Release()
					os.Exit(0)
				}
			case key.Event:
				manageKeys(ev, window, scr, sz, cp)
			case error:
				log.Print(ev)
			case size.Event:
				sz = ev
				log.Println("Window resizing to", sz)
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
	case key_move_left:
		cp.centre -= complex(TRANSLATE_SPEED*cp.radius, 0.0)
		updateComplexPlane(cp, sz.WidthPx, sz.HeightPx)
		drawFrame(window, scr, sz, cp)
	case key_move_right:
		cp.centre += complex(TRANSLATE_SPEED*cp.radius, 0.0)
		updateComplexPlane(cp, sz.WidthPx, sz.HeightPx)
		drawFrame(window, scr, sz, cp)
	case key_move_up:
		cp.centre -= complex(0.0, TRANSLATE_SPEED*cp.radius)
		updateComplexPlane(cp, sz.WidthPx, sz.HeightPx)
		drawFrame(window, scr, sz, cp)
	case key_move_down:
		cp.centre += complex(0.0, TRANSLATE_SPEED*cp.radius)
		updateComplexPlane(cp, sz.WidthPx, sz.HeightPx)
		drawFrame(window, scr, sz, cp)
	case key_zoom_in:
		cp.radius /= ZOOM_SPEED
		updateComplexPlane(cp, sz.WidthPx, sz.HeightPx)
		drawFrame(window, scr, sz, cp)
	case key_zoom_out:
		cp.radius *= ZOOM_SPEED
		updateComplexPlane(cp, sz.WidthPx, sz.HeightPx)
		drawFrame(window, scr, sz, cp)
	case key_home:
		cp = newComplexPlane(PLANE_CENTRE_START, PLANE_RADIUS_START, START_WINDOW_WIDTH, START_WINDOW_HEIGHT)
		drawFrame(window, scr, sz, cp)
	case key_increase_iters:
		increaseIters()
		drawFrame(window, scr, sz, cp)
	case key_decrease_iters:
		decreaseIters()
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
