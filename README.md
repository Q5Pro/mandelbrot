# mandelbrot

Parallel Mandelbrot and Julia set renderer that writes PNG images.

## Features

- Uses every CPU core (one goroutine per row band)
- Smooth coloring with several palettes
- Zoom anywhere with -x, -y, -zoom
- Julia set mode

## Usage

```bash
go build -o mandelbrot .
./mandelbrot -o out.png
./mandelbrot -w 1920 -h 1080 -x -0.743643 -y 0.131825 -zoom 5000 -iter 2000
./mandelbrot -julia -cr -0.8 -ci 0.156 -palette fire
```

## License

MIT — see [LICENSE](LICENSE).

---

Made in discord.gg/codeshare · astra-dev.com.tr
