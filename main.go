package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"runtime"
	"sync"
)

const (
	width      = 2400
	height     = 1800
	maxIter    = 1000
	xMin, xMax = -2.5, 1.0
	yMin, yMax = -1.25, 1.25
)

// mandelbrot computes the escape time for point (cx, cy)
func mandelbrot(cx, cy float64) int {
	var x, y, xx, yy float64

	for i := 0; i < maxIter; i++ {
		xx = x * x
		yy = y * y

		if xx+yy > 4 {
			return i
		}

		y = 2*x*y + cy
		x = xx - yy + cx
	}

	return maxIter
}

// getColor maps iteration count to RGB color
func getColor(iter int) color.RGBA {
	if iter == maxIter {
		return color.RGBA{0, 0, 0, 255}
	}

	t := float64(iter) / float64(maxIter)

	r := uint8(9 * (1 - t) * t * t * t * 255)
	g := uint8(15 * (1 - t) * (1 - t) * t * t * 255)
	b := uint8(8.5 * (1 - t) * (1 - t) * (1 - t) * t * 255)

	return color.RGBA{r, g, b, 255}
}

func renderRow(img *image.RGBA, y int, wg *sync.WaitGroup) {
	defer wg.Done()

	for x := 0; x < width; x++ {
		cx := xMin + (xMax-xMin)*float64(x)/float64(width)
		cy := yMin + (yMax-yMin)*float64(y)/float64(height)

		iter := mandelbrot(cx, cy)
		img.Set(x, y, getColor(iter))
	}
}

func main() {
	runtime.GOMAXPROCS(runtime.NumCPU())

	img := image.NewRGBA(image.Rect(0, 0, width, height))

	var wg sync.WaitGroup
	for y := 0; y < height; y++ {
		wg.Add(1)
		go renderRow(img, y, &wg)
	}
	wg.Wait()

	f, err := os.Create("mandelbrot.png")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	if err := png.Encode(f, img); err != nil {
		panic(err)
	}

	println("Generated: mandelbrot.png")
}
