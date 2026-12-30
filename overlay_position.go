package main

// bottomCenter computes a window origin within the usable screen rectangle,
// using top-left screen coordinates, including negative origins on extra monitors.
func bottomCenter(ax, ay, aw, ah, width, height, gap int) (int, int) {
	return ax + max(0, (aw-width)/2), ay + max(0, ah-height-gap)
}
