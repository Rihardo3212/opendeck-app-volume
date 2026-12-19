// docimg renders the logo and key preview used in the README:
//
//	go run ./tools/docimg docs
package main

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"os"
	"path/filepath"

	"appvolume/render"
)

func main() {
	dir := "docs"
	if len(os.Args) > 1 {
		dir = os.Args[1]
	}
	green := color.RGBA{0x1d, 0xb9, 0x54, 0xff}

	logo := render.Glyph(render.GlyphSpeaker, 256, green, color.White)
	roundCorners(logo, 56)
	write(filepath.Join(dir, "logo.png"), logo)

	// A 3x2 key grid like the Ajazz AKP03E, with one app selected and one muted.
	speaker := render.Glyph(render.GlyphSpeaker, 128, green, color.White)
	keys := []*image.RGBA{
		render.Key(&render.App{Name: "Spotify", Icon: speaker, Volume: 0.62}, true),
		render.Key(&render.App{Name: "Discord", Volume: 0.35}, false),
		render.Key(&render.App{Name: "Firefox", Volume: 1}, false),
		render.Key(&render.App{Name: "Steam", Volume: 0.4, Muted: true}, false),
		render.Key(nil, false),
		render.Key(nil, false),
	}
	const size, gap = 144, 14
	sheet := image.NewRGBA(image.Rect(0, 0, 3*size+4*gap, 2*size+3*gap))
	draw.Draw(sheet, sheet.Bounds(), image.NewUniform(color.RGBA{0x2b, 0x2b, 0x2b, 0xff}), image.Point{}, draw.Src)
	for i, k := range keys {
		x, y := gap+(i%3)*(size+gap), gap+(i/3)*(size+gap)
		draw.Draw(sheet, image.Rect(x, y, x+size, y+size), k, image.Point{}, draw.Src)
	}
	write(filepath.Join(dir, "keys.png"), sheet)
}

// roundCorners makes the corners outside radius r transparent (with a soft edge).
func roundCorners(img *image.RGBA, r int) {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			cx, cy := -1.0, -1.0
			switch {
			case x < r && y < r:
				cx, cy = float64(r), float64(r)
			case x >= w-r && y < r:
				cx, cy = float64(w-r), float64(r)
			case x < r && y >= h-r:
				cx, cy = float64(r), float64(h-r)
			case x >= w-r && y >= h-r:
				cx, cy = float64(w-r), float64(h-r)
			}
			if cx < 0 {
				continue
			}
			dx, dy := float64(x)+0.5-cx, float64(y)+0.5-cy
			d := math.Sqrt(dx*dx+dy*dy) - float64(r)
			if d <= -0.5 {
				continue
			}
			a := 0.0
			if d < 0.5 {
				a = 0.5 - d
			}
			o := img.PixOffset(b.Min.X+x, b.Min.Y+y)
			for i := 0; i < 4; i++ { // premultiplied RGBA: scale every channel
				img.Pix[o+i] = uint8(float64(img.Pix[o+i]) * a)
			}
		}
	}
}

func write(path string, img image.Image) {
	if err := os.WriteFile(path, render.PNG(img), 0o644); err != nil {
		panic(err)
	}
}
