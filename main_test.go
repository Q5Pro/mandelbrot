// Made in discord.gg/codeshare · astra-dev.com.tr
package main

import "testing"

func TestEscape(t *testing.T) {
	if escape(0, 0, 0, 0, 100) != -1 {
		t.Error("origin should be inside the set")
	}
	if escape(0, 0, 2, 2, 100) < 0 {
		t.Error("2+2i should escape")
	}
}

func TestRenderSize(t *testing.T) {
	img := render(params{w: 40, h: 20, maxIter: 50, cx: -0.6, zoom: 1}, "gray")
	if b := img.Bounds(); b.Dx() != 40 || b.Dy() != 20 {
		t.Fatalf("bad size %v", b)
	}
}
