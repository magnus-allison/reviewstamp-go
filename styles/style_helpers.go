package styles

import (
	"image/color"
	"math"
	"strings"

	"github.com/fogleman/gg"
	"golang.org/x/image/font"
)

func drawGlassCard(dc *gg.Context, x, y, w, h, radius float64, overlayOpacity float64) {
	shadowOpacity := math.Max(0.14, overlayOpacity*0.42)
	dc.SetColor(color.NRGBA{6, 10, 18, uint8(math.Round(255 * shadowOpacity))})
	dc.DrawRoundedRectangle(x, y+22, w, h, radius)
	dc.Fill()

	cardFill := gg.NewLinearGradient(x, y, x+w, y+h)
	cardFill.AddColorStop(0, color.NRGBA{15, 21, 32, 212})
	cardFill.AddColorStop(0.55, color.NRGBA{30, 23, 39, 196})
	cardFill.AddColorStop(1, color.NRGBA{72, 40, 24, 184})
	dc.SetFillStyle(cardFill)
	dc.DrawRoundedRectangle(x, y, w, h, radius)
	dc.Fill()

	sheen := gg.NewLinearGradient(x, y, x, y+h)
	sheen.AddColorStop(0, color.NRGBA{255, 255, 255, 34})
	sheen.AddColorStop(0.4, color.NRGBA{255, 255, 255, 8})
	sheen.AddColorStop(1, color.NRGBA{255, 255, 255, 0})
	dc.SetFillStyle(sheen)
	dc.DrawRoundedRectangle(x+2, y+2, w-4, h-4, radius-2)
	dc.Fill()

	dc.SetLineWidth(2)
	dc.SetColor(color.NRGBA{255, 255, 255, 40})
	dc.DrawRoundedRectangle(x+1, y+1, w-2, h-2, radius-1)
	dc.Stroke()
}

func drawDecorativeAccents(dc *gg.Context, x, y, w, h, radius float64) {
	dc.Push()
	dc.DrawRoundedRectangle(x, y, w, h, radius)
	dc.Clip()

	halo := gg.NewRadialGradient(x+w*0.84, y+h*0.22, 20, x+w*0.84, y+h*0.22, 250)
	halo.AddColorStop(0, color.NRGBA{255, 185, 110, 76})
	halo.AddColorStop(1, color.NRGBA{255, 185, 110, 0})
	dc.SetFillStyle(halo)
	dc.DrawRectangle(x, y, w, h)
	dc.Fill()

	dc.SetLineWidth(2)
	for i := 0; i < 4; i++ {
		alpha := uint8(28 - i*5)
		dc.SetColor(color.NRGBA{255, 255, 255, alpha})
		dc.DrawCircle(x+w+120, y+250, 170+float64(i*42))
		dc.Stroke()
	}

	for row := 0; row < 5; row++ {
		for col := 0; col < 7; col++ {
			dc.SetColor(color.NRGBA{255, 211, 156, 50})
			dc.DrawCircle(x+86+float64(col*22), y+h-168+float64(row*22), 2.6)
			dc.Fill()
		}
	}

	dc.Pop()
}

func drawLabelPill(dc *gg.Context, label string, face font.Face, x, y float64, fill color.NRGBA, stroke color.NRGBA, textColor color.NRGBA) {
	displayLabel := strings.ToUpper(label)
	labelWidth, labelHeight := MeasureString(dc, face, displayLabel)
	pillW := labelWidth + 54
	pillH := labelHeight + 22
	drawInfoPill(dc, x, y, pillW, pillH, pillH/2, fill, stroke)
	dc.SetFontFace(face)
	dc.SetColor(textColor)
	labelX := x + (pillW-labelWidth)/2
	labelY := y + pillH/2 - 7
	dc.DrawStringAnchored(displayLabel, labelX, labelY, 0, 0.5)
}

func drawInfoPill(dc *gg.Context, x, y, w, h, radius float64, fill color.NRGBA, stroke color.NRGBA) {
	dc.SetColor(fill)
	dc.DrawRoundedRectangle(x, y, w, h, radius)
	dc.Fill()
	dc.SetLineWidth(1.5)
	dc.SetColor(stroke)
	dc.DrawRoundedRectangle(x+0.75, y+0.75, w-1.5, h-1.5, radius-0.75)
	dc.Stroke()
}

func drawAuthorName(dc *gg.Context, name string, face font.Face, x, y float64, accent color.NRGBA) {
	dc.SetFontFace(face)
	dc.SetColor(accent)
	dc.DrawRoundedRectangle(x, y-14, 56, 6, 3)
	dc.Fill()
	dc.SetColor(color.NRGBA{255, 248, 240, 255})
	dc.DrawStringAnchored(name, x, y+34, 0, 0.5)
}
