package main

func main() {
	// Create complex plane
	cp := newComplexPlane(PLANE_CENTRE_START, PLANE_RADIUS_START, START_WINDOW_WIDTH, START_WINDOW_HEIGHT)

	// Create and operate window
	operateWindow(cp)
}
