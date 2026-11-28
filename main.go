// Made in discord.gg/codeshare · astra-dev.com.tr
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"runtime"
	"sync"
	"time"
)

type params struct {
	w, h, maxIter int
	cx, cy, zoom  float64
	julia         bool
	jr, ji        float64
}

// escape returns a smooth iteration count, or -1 if the point is in the set.
func escape(zr, zi, cr, ci float64, maxIter int) float64 {
	for i := 0; i < maxIter; i++ {
		zr2, zi2 := zr*zr, zi*zi
		if zr2+zi2 > 256 {
			logZn := math.Log(zr2+zi2) / 2
			nu := math.Log(logZn/math.Ln2) / math.Ln2
			return float64(i) + 1 - nu
		}
		zr, zi = zr2-zi2+cr, 2*zr*zi+ci
	}
	return -1
}

func palette(name string, t float64) color.RGBA {
	switch name {
	case "fire":
		return color.RGBA{uint8(255 * math.Min(1, t*3)), uint8(255 * math.Max(0, math.Min(1, t*3-1))), uint8(255 * math.Max(0, t*3-2)), 255}
	case "gray":
		v := uint8(255 * t)
		return color.RGBA{v, v, v, 255}
	default: // "ocean" sinusoidal palette
		r := 0.5 + 0.5*math.Cos(2*math.Pi*(t+0.00))
		g := 0.5 + 0.5*math.Cos(2*math.Pi*(t+0.10))
		b := 0.5 + 0.5*math.Cos(2*math.Pi*(t+0.20))
		return color.RGBA{uint8(255 * r), uint8(255 * g), uint8(255 * b), 255}
	}
}

func render(p params, pal string) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, p.w, p.h))
	scale := 3.0 / (p.zoom * float64(p.h))
	rows := make(chan int, p.h)
	for y := 0; y < p.h; y++ {
		rows <- y
	}
	close(rows)
	var wg sync.WaitGroup
	for n := 0; n < runtime.NumCPU(); n++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for y := range rows {
				for x := 0; x < p.w; x++ {
					re := p.cx + (float64(x)-float64(p.w)/2)*scale
					im := p.cy - (float64(y)-float64(p.h)/2)*scale
					var v float64
					if p.julia {
						v = escape(re, im, p.jr, p.ji, p.maxIter)
					} else {
						v = escape(0, 0, re, im, p.maxIter)
					}
					if v < 0 {
						img.SetRGBA(x, y, color.RGBA{0, 0, 0, 255})
						continue
					}
					t := math.Mod(math.Sqrt(v)/8, 1)
					img.SetRGBA(x, y, palette(pal, t))
				}
			}
		}()
	}
	wg.Wait()
	return img
}

func main() {
	var p params
	flag.IntVar(&p.w, "w", 1200, "width")
	flag.IntVar(&p.h, "h", 800, "height")
	flag.IntVar(&p.maxIter, "iter", 500, "max iterations")
	flag.Float64Var(&p.cx, "x", -0.6, "center real part")
	flag.Float64Var(&p.cy, "y", 0, "center imaginary part")
	flag.Float64Var(&p.zoom, "zoom", 1, "zoom factor")
	flag.BoolVar(&p.julia, "julia", false, "render a Julia set")
	flag.Float64Var(&p.jr, "cr", -0.8, "Julia constant real part")
	flag.Float64Var(&p.ji, "ci", 0.156, "Julia constant imaginary part")
	pal := flag.String("palette", "ocean", "ocean | fire | gray")
	out := flag.String("o", "mandelbrot.png", "output file")
	flag.Parse()
	if p.julia && p.cx == -0.6 {
		p.cx = 0
	}
	if p.w <= 0 || p.h <= 0 || p.zoom <= 0 || p.maxIter <= 0 {
		fmt.Fprintln(os.Stderr, "error: size, zoom and iter must be positive")
		os.Exit(1)
	}

	start := time.Now()
	img := render(p, *pal)
	f, err := os.Create(*out)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Printf("%dx%d rendered in %v on %d cores -> %s\n", p.w, p.h, time.Since(start).Round(time.Millisecond), runtime.NumCPU(), *out)
}
