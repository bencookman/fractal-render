package main

import (
	"fmt"
	"image"
	"image/color"
	"log"

	"golang.org/x/exp/shiny/driver"
	"golang.org/x/exp/shiny/screen"
	"golang.org/x/mobile/event/key"
	"golang.org/x/mobile/event/lifecycle"
	"golang.org/x/mobile/event/paint"
	"golang.org/x/mobile/event/size"
)

const (
	window_width  = 256
	window_height = 256
)

func main() {
	driver.Main(func(scr screen.Screen) {
		// Create window
		window, err := scr.NewWindow(&screen.NewWindowOptions{
			Title:  "Basic Shiny Example",
			Width:  window_width,
			Height: window_height,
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
				if ev.Code == key.CodeEscape {
					return
				}
			case error:
				log.Print(ev)
			case size.Event:
				sz = ev
			case paint.Event:
				draw_frame(window, scr, sz)
			}
		}
	})
}

func draw_frame(window screen.Window, scr screen.Screen, sz size.Event) {
	// Default to white screen
	// window.Fill(sz.Bounds(), color.RGBA{0xff, 0xff, 0xff, 0xff}, screen.Src)

	// Create and fill image buffer
	size0 := image.Point{sz.Bounds().Max.X, sz.Bounds().Max.Y}
	img_buf, err := scr.NewBuffer(size0)
	if err != nil {
		log.Fatal(err)
	}
	defer img_buf.Release()
	pix_buf := img_buf.RGBA()
	bounds := pix_buf.Bounds()
	fmt.Println(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			pix_buf.SetRGBA(x, y, color.RGBA{uint8(x), uint8(y), 0xff, 0xff})
		}
	}

	// Create from image and draw it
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
