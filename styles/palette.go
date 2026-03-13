package styles

import (
	"image"
	"image/color"
	"math"
)

type AccentPalette struct {
	PillFill   color.NRGBA
	PillStroke color.NRGBA
	PillText   color.NRGBA
	Accent     color.NRGBA
	AccentSoft color.NRGBA
}

func ExtractAccentPalette(img image.Image) AccentPalette {
	r, g, b := sampleRepresentativeColor(img)
	h, s, l := rgbToHsl(r, g, b)

	if s < 0.2 {
		s = 0.2
	}
	if s > 0.72 {
		s = 0.72
	}
	if l < 0.34 {
		l = 0.34
	}
	if l > 0.68 {
		l = 0.68
	}

	r, g, b = hslToRgb(h, s, l)
	accent := color.NRGBA{R: r, G: g, B: b, A: 255}
	stroke := color.NRGBA{
		R: scaleChannel(r, 0.58),
		G: scaleChannel(g, 0.58),
		B: scaleChannel(b, 0.58),
		A: 188,
	}
	soft := color.NRGBA{
		R: mixChannel(r, 255, 0.14),
		G: mixChannel(g, 255, 0.14),
		B: mixChannel(b, 255, 0.14),
		A: 176,
	}

	text := color.NRGBA{255, 250, 242, 255}
	if relativeLuminance(accent) > 0.58 {
		text = color.NRGBA{26, 20, 16, 255}
	}

	return AccentPalette{
		PillFill:   color.NRGBA{accent.R, accent.G, accent.B, 236},
		PillStroke: stroke,
		PillText:   text,
		Accent:     accent,
		AccentSoft: soft,
	}
}

func sampleRepresentativeColor(img image.Image) (uint8, uint8, uint8) {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	if width == 0 || height == 0 {
		return 255, 168, 112
	}

	stepX := maxInt(1, width/48)
	stepY := maxInt(1, height/48)

	var vividR, vividG, vividB, vividWeight float64
	var allR, allG, allB, allWeight float64

	for y := bounds.Min.Y; y < bounds.Max.Y; y += stepY {
		for x := bounds.Min.X; x < bounds.Max.X; x += stepX {
			rr, gg, bb, aa := img.At(x, y).RGBA()
			if aa < 0x8000 {
				continue
			}

			r := float64(rr >> 8)
			g := float64(gg >> 8)
			b := float64(bb >> 8)
			_, sat, light := rgbToHsl(uint8(r), uint8(g), uint8(b))

			allR += r
			allG += g
			allB += b
			allWeight++

			if sat < 0.18 || light < 0.16 || light > 0.84 {
				continue
			}

			weight := 0.35 + sat*1.65 + (1 - math.Abs(light-0.52))
			vividR += r * weight
			vividG += g * weight
			vividB += b * weight
			vividWeight += weight
		}
	}

	if vividWeight > 0 {
		return uint8(vividR / vividWeight), uint8(vividG / vividWeight), uint8(vividB / vividWeight)
	}
	if allWeight > 0 {
		return uint8(allR / allWeight), uint8(allG / allWeight), uint8(allB / allWeight)
	}
	return 255, 168, 112
}

func rgbToHsl(r, g, b uint8) (float64, float64, float64) {
	rf := float64(r) / 255
	gf := float64(g) / 255
	bf := float64(b) / 255

	maxValue := math.Max(rf, math.Max(gf, bf))
	minValue := math.Min(rf, math.Min(gf, bf))
	l := (maxValue + minValue) / 2

	if maxValue == minValue {
		return 0, 0, l
	}

	delta := maxValue - minValue
	s := delta / (1 - math.Abs(2*l-1))

	var h float64
	switch maxValue {
	case rf:
		h = math.Mod((gf-bf)/delta, 6)
	case gf:
		h = ((bf-rf)/delta + 2)
	default:
		h = ((rf-gf)/delta + 4)
	}

	h *= 60
	if h < 0 {
		h += 360
	}
	return h, s, l
}

func hslToRgb(h, s, l float64) (uint8, uint8, uint8) {
	c := (1 - math.Abs(2*l-1)) * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := l - c/2

	var rf, gf, bf float64
	switch {
	case h < 60:
		rf, gf, bf = c, x, 0
	case h < 120:
		rf, gf, bf = x, c, 0
	case h < 180:
		rf, gf, bf = 0, c, x
	case h < 240:
		rf, gf, bf = 0, x, c
	case h < 300:
		rf, gf, bf = x, 0, c
	default:
		rf, gf, bf = c, 0, x
	}

	return uint8(math.Round((rf + m) * 255)), uint8(math.Round((gf + m) * 255)), uint8(math.Round((bf + m) * 255))
}

func relativeLuminance(c color.NRGBA) float64 {
	return (0.2126*float64(c.R) + 0.7152*float64(c.G) + 0.0722*float64(c.B)) / 255
}

func scaleChannel(value uint8, factor float64) uint8 {
	return uint8(math.Round(math.Max(0, math.Min(255, float64(value)*factor))))
}

func mixChannel(a uint8, b uint8, ratio float64) uint8 {
	return uint8(math.Round((float64(a) * (1 - ratio)) + (float64(b) * ratio)))
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
