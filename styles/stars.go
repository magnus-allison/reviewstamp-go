package styles

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"os"
	"sync"

	"github.com/fogleman/gg"
	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
)

type rasterCacheKey struct {
	path string
	size int
}

var (
	rasterCacheMu sync.RWMutex
	rasterCache   = map[rasterCacheKey]image.Image{}
)

func RasterizeSVG(path string, w, h int) (image.Image, error) {
	if w == h {
		key := rasterCacheKey{path: path, size: w}
		rasterCacheMu.RLock()
		cached := rasterCache[key]
		rasterCacheMu.RUnlock()
		if cached != nil {
			return cached, nil
		}

		img, err := renderSVG(path, w, h)
		if err != nil {
			return nil, err
		}

		rasterCacheMu.Lock()
		rasterCache[key] = img
		rasterCacheMu.Unlock()
		return img, nil
	}

	return renderSVG(path, w, h)
}

func renderSVG(path string, w, h int) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open svg %s: %w", path, err)
	}
	defer f.Close()

	icon, err := oksvg.ReadIconStream(f)
	if err != nil {
		return nil, fmt.Errorf("parse svg %s: %w", path, err)
	}

	icon.SetTarget(0, 0, float64(w), float64(h))
	rgba := image.NewRGBA(image.Rect(0, 0, w, h))
	scanner := rasterx.NewScannerGV(w, h, rgba, rgba.Bounds())
	dasher := rasterx.NewDasher(w, h, scanner)
	icon.Draw(dasher, 1.0)

	return rgba, nil
}

func DrawStars(dc *gg.Context, filled int, total int, x, y float64, layout PosterLayout) error {
	return DrawStarsSized(dc, filled, total, x, y, layout.StarSize, layout.StarGap, layout.StarFullSVG, layout.StarEmptySVG)
}

func DrawStarsSized(dc *gg.Context, filled int, total int, x, y float64, starSize int, starGap int, fullStarSVG string, emptyStarSVG string) error {
	fullStar, err := RasterizeSVG(fullStarSVG, starSize, starSize)
	if err != nil {
		return err
	}
	emptyStar, err := RasterizeSVG(emptyStarSVG, starSize, starSize)
	if err != nil {
		return err
	}

	for i := 0; i < total; i++ {
		px := int(x) + i*(starSize+starGap)
		py := int(y)
		star := emptyStar
		if i < filled {
			star = fullStar
		}
		draw.Draw(
			dc.Image().(*image.RGBA),
			image.Rect(px, py, px+starSize, py+starSize),
			star,
			image.Point{},
			draw.Over,
		)
	}
	return nil
}

func DrawStarsTinted(dc *gg.Context, filled int, total int, x, y float64, starSize int, starGap int, fullStarSVG string, emptyStarSVG string, fullColor color.NRGBA, emptyColor color.NRGBA) error {
	fullStar, err := RasterizeSVG(fullStarSVG, starSize, starSize)
	if err != nil {
		return err
	}
	emptyStar, err := RasterizeSVG(emptyStarSVG, starSize, starSize)
	if err != nil {
		return err
	}

	tintedFull := tintImage(fullStar, fullColor)
	tintedEmpty := tintImage(emptyStar, emptyColor)

	for i := 0; i < total; i++ {
		px := int(x) + i*(starSize+starGap)
		py := int(y)
		star := tintedEmpty
		if i < filled {
			star = tintedFull
		}
		draw.Draw(
			dc.Image().(*image.RGBA),
			image.Rect(px, py, px+starSize, py+starSize),
			star,
			image.Point{},
			draw.Over,
		)
	}
	return nil
}

func tintImage(src image.Image, tint color.NRGBA) image.Image {
	bounds := src.Bounds()
	dst := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			_, _, _, a := src.At(x, y).RGBA()
			if a == 0 {
				continue
			}
			alpha := uint8(a >> 8)
			outAlpha := uint8((uint16(alpha) * uint16(tint.A)) / 255)
			dst.Set(x, y, color.NRGBA{R: tint.R, G: tint.G, B: tint.B, A: outAlpha})
		}
	}
	return dst
}
