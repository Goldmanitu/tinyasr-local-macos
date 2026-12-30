package main

import "testing"

func TestBottomCenter(t *testing.T) {
	for _, c := range []struct{ a, b, w, h, ow, oh, g, x, y int }{
		{0, 24, 1440, 820, 170, 56, 18, 635, 770},
		{-1920, 24, 1920, 1056, 170, 56, 18, -1045, 1006},
		{1440, -200, 1920, 1000, 170, 56, 18, 2315, 726},
		{-100, -100, 100, 30, 170, 56, 18, -100, -100},
	} {
		x, y := bottomCenter(c.a, c.b, c.w, c.h, c.ow, c.oh, c.g)
		if x != c.x || y != c.y {
			t.Errorf("%+v => %d,%d want %d,%d", c, x, y, c.x, c.y)
		}
	}
}
