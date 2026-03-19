package main

import (
	"image"
	"image/color"
	"log"
	"os"
	"time"

	"golang.org/x/exp/shiny/driver"
	"golang.org/x/exp/shiny/screen"
	"golang.org/x/mobile/event/key"
	"golang.org/x/mobile/event/lifecycle"
	"golang.org/x/mobile/event/paint"
	"golang.org/x/mobile/event/size"
)

const (
	START_WINDOW_WIDTH  int           = 800
	START_WINDOW_HEIGHT int           = 600
	WINDOW_TITLE        string        = "Fractal Render"
	PROFILE_PERIOD      time.Duration = 10.0 * time.Second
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

	key_switch_mandel = key.CodeM
)

var (
	mandelInJulia bool = false
)

func operateWindow() {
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
				manageKeys(ev, window, scr, sz)
			case error:
				log.Print(ev)
			case size.Event:
				sz = ev
				log.Println("Window resizing to", sz)
				updateComplexPlane(mv.cp, sz.WidthPx, sz.HeightPx)
				updateComplexPlane(jv.cp, sz.WidthPx, sz.HeightPx)
			case paint.Event:
				drawFrame(window, scr, sz)
			}
		}
	})

}

func manageKeys(ev key.Event, window screen.Window, scr screen.Screen, sz size.Event) {
	if ev.Direction == key.DirNone || ev.Direction == key.DirRelease {
		return
	}
	var cp *ComplexPlane
	if mandelInJulia {
		cp = jv.cp
	} else {
		cp = mv.cp
	}
	switch ev.Code {
	case key.CodeEscape:
		window.Release()
		os.Exit(0)
	case key_move_left:
		cp.centre -= complex(TRANSLATE_SPEED*cp.radius, 0.0)
		updateComplexPlane(cp, sz.WidthPx, sz.HeightPx)
	case key_move_right:
		cp.centre += complex(TRANSLATE_SPEED*cp.radius, 0.0)
		updateComplexPlane(cp, sz.WidthPx, sz.HeightPx)
	case key_move_up:
		cp.centre -= complex(0.0, TRANSLATE_SPEED*cp.radius)
		updateComplexPlane(cp, sz.WidthPx, sz.HeightPx)
	case key_move_down:
		cp.centre += complex(0.0, TRANSLATE_SPEED*cp.radius)
		updateComplexPlane(cp, sz.WidthPx, sz.HeightPx)
	case key_zoom_in:
		cp.radius /= ZOOM_SPEED
		updateComplexPlane(cp, sz.WidthPx, sz.HeightPx)
	case key_zoom_out:
		cp.radius *= ZOOM_SPEED
		updateComplexPlane(cp, sz.WidthPx, sz.HeightPx)
	case key_home:
		if mandelInJulia {
			jv.cp = newComplexPlane(PLANE_CENTRE_START, PLANE_RADIUS_START, START_WINDOW_WIDTH, START_WINDOW_HEIGHT)
		} else {
			mv.cp = newComplexPlane(PLANE_CENTRE_START, PLANE_RADIUS_START, START_WINDOW_WIDTH, START_WINDOW_HEIGHT)
		}
		log.Println(mv.cp)
		log.Println(jv.cp)
		updateComplexPlane(cp, sz.WidthPx, sz.HeightPx)
	case key_increase_iters:
		if mandelInJulia {
			increaseJuliaIters()
		} else {
			increaseMandelbrotIters()
		}
	case key_decrease_iters:
		if mandelInJulia {
			decreaseJuliaIters()
		} else {
			decreaseMandebrotIters()
		}
	case key_switch_mandel:
		mandelInJulia = !mandelInJulia
		if mandelInJulia {
			jv.c = mv.cp.centre
			jv.cp = newComplexPlane(PLANE_CENTRE_START, PLANE_RADIUS_START, START_WINDOW_WIDTH, START_WINDOW_HEIGHT)
			updateComplexPlane(jv.cp, sz.WidthPx, sz.HeightPx)
		}
	}

	drawFrame(window, scr, sz)
}

func drawFrame(window screen.Window, scr screen.Screen, sz size.Event) {
	// Default to white screen
	window.Fill(sz.Bounds(), color.Black, screen.Src)

	// Create and fill image buffer
	size0 := image.Point{sz.Bounds().Max.X, sz.Bounds().Max.Y}
	img_buf, err := scr.NewBuffer(size0)
	if err != nil {
		log.Fatal(err)
	}
	defer img_buf.Release()
	fillImage(img_buf.RGBA())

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

func fillImage(pix_buf *image.RGBA) {
	bounds := pix_buf.Bounds()
	var cp *ComplexPlane
	if mandelInJulia {
		cp = jv.cp
	} else {
		cp = mv.cp
	}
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
	var rgba color.RGBA
	if mandelInJulia {
		n_iters, z_end := juliaIterate(z)
		rgba = juliaRGBA(n_iters, z_end)
	} else {
		n_iters, z_end := mandelbrotIterate(z)
		rgba = mandelbrotRGBA(z, n_iters, z_end)
	}
	return rgba

}
