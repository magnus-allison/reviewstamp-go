package styles

import (
	"image/color"
	"strings"

	"github.com/fogleman/gg"
	"golang.org/x/image/font"
)

func DrawText(text string, face font.Face, x float64, y float64, maxWidth float64, lineSpacing float64, dc *gg.Context) {
	dc.SetFontFace(face)
	dc.SetColor(color.NRGBA{5, 8, 15, 110})
	dc.DrawStringWrapped(text, x, y+3, 0, 0, maxWidth, lineSpacing, gg.AlignLeft)
	dc.SetColor(color.NRGBA{255, 249, 242, 255})
	dc.DrawStringWrapped(text, x, y, 0, 0, maxWidth, lineSpacing, gg.AlignLeft)
}

func DrawTextColored(text string, face font.Face, x float64, y float64, maxWidth float64, lineSpacing float64, textColor color.NRGBA, dc *gg.Context) {
	dc.SetFontFace(face)
	dc.SetColor(textColor)
	dc.DrawStringWrapped(text, x, y, 0, 0, maxWidth, lineSpacing, gg.AlignLeft)
}

func WrappedTextMetrics(dc *gg.Context, face font.Face, text string, maxWidth float64, lineSpacing float64) ([]string, float64) {
	dc.SetFontFace(face)
	lines := dc.WordWrap(text, maxWidth)
	joined := strings.Join(lines, "\n")
	_, height := dc.MeasureMultilineString(joined, lineSpacing)
	return lines, height
}

func FitTextFace(fontName string, text string, startSize float64, minSize float64, maxWidth float64, maxHeight float64, lineSpacing float64, dc *gg.Context) (font.Face, error) {
	for size := startSize; size >= minSize; size -= 2 {
		face, err := LoadFontFace(fontName, size)
		if err != nil {
			return nil, err
		}
		_, height := WrappedTextMetrics(dc, face, text, maxWidth, lineSpacing)
		if height <= maxHeight {
			return face, nil
		}
		CloseFontFace(face)
	}

	face, err := LoadFontFace(fontName, minSize)
	if err != nil {
		return nil, err
	}
	return face, nil
}

func MeasureString(dc *gg.Context, face font.Face, text string) (float64, float64) {
	dc.SetFontFace(face)
	return dc.MeasureString(text)
}
