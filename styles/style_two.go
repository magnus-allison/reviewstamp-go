package styles

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	"github.com/fogleman/gg"
)

type styleTwo struct{}

func (s styleTwo) ID() string {
	return StyleTwo
}

func (s styleTwo) Render(dc *gg.Context, data CardData) error {
	layout := data.Layout
	palette := data.Palette

	margin := math.Max(layout.OverlayMargin, 90)
	cardRadius := layout.OverlayRadius + 22
	cardX := margin
	cardY := margin
	cardW := float64(layout.Width) - (2 * margin)
	cardH := float64(layout.Height) - (2 * margin)
	textX := cardX + 78
	contentWidth := cardW - 156
	reviewTopBase := cardY + 260
	reviewAreaHeight := cardH - 520

	dc.SetColor(color.NRGBA{12, 18, 28, 45})
	dc.DrawRoundedRectangle(cardX+6, cardY+8, cardW, cardH, cardRadius)
	dc.Fill()

	dc.SetColor(color.NRGBA{12, 18, 28, 70})
	dc.DrawRoundedRectangle(cardX+12, cardY+16, cardW, cardH, cardRadius)
	dc.Fill()

	cardFill := gg.NewLinearGradient(cardX, cardY, cardX+cardW, cardY+cardH)
	cardFill.AddColorStop(0, color.NRGBA{255, 255, 255, 238})
	cardFill.AddColorStop(1, color.NRGBA{236, 242, 252, 242})
	dc.SetFillStyle(cardFill)
	dc.DrawRoundedRectangle(cardX, cardY, cardW, cardH, cardRadius)
	dc.Fill()

	dc.SetColor(color.NRGBA{255, 255, 255, 180})
	dc.DrawRoundedRectangle(cardX+2, cardY+2, cardW-4, cardH-4, cardRadius-2)
	dc.Stroke()

	dc.SetColor(color.NRGBA{255, 255, 255, 120})
	dc.DrawRoundedRectangle(cardX+10, cardY+12, cardW-20, 6, 3)
	dc.Fill()

	accentBand := gg.NewLinearGradient(cardX, cardY, cardX+cardW, cardY)
	accentBand.AddColorStop(0, palette.AccentSoft)
	accentBand.AddColorStop(1, palette.Accent)
	dc.SetFillStyle(accentBand)
	dc.DrawRoundedRectangle(cardX+48, cardY+44, cardW-96, 14, 7)
	dc.Fill()

	labelFace, err := LoadFontFace("smallcaps", 30)
	if err != nil {
		return err
	}
	defer CloseFontFace(labelFace)
	dc.SetFontFace(labelFace)
	dc.SetColor(color.NRGBA{34, 38, 48, 255})
	dc.DrawStringAnchored("VERIFIED REVIEW", textX, cardY+108, 0, 0.5)

	scoreFace, err := LoadFontFace("medium", 32)
	if err != nil {
		return err
	}
	defer CloseFontFace(scoreFace)
	scoreLabel := fmt.Sprintf("%d/%d", data.Stars, MaxStars)
	starY := cardY + 158
	starBlockWidth := float64((MaxStars * 30) + ((MaxStars - 1) * 10))
	emptyStar := palette.AccentSoft
	emptyStar.A = 150
	if err := DrawStarsTinted(dc, data.Stars, MaxStars, textX, starY, 30, 10, layout.StarFullSVG, layout.StarEmptySVG, palette.Accent, emptyStar); err != nil {
		return err
	}
	separatorX := textX + starBlockWidth + 12
	dc.SetColor(color.NRGBA{palette.Accent.R, palette.Accent.G, palette.Accent.B, 90})
	dc.DrawRoundedRectangle(separatorX, starY-2, 2, 34, 1)
	dc.Fill()
	dc.SetFontFace(scoreFace)
	dc.SetColor(color.NRGBA{17, 24, 39, 220})
	dc.DrawStringAnchored(scoreLabel, textX+starBlockWidth+24, starY+16, 0, 0.5)

	reviewFace, err := FitTextFace(data.ReviewFont, data.Text, layout.ReviewFontSize-10, layout.ReviewMinFontSize, contentWidth, reviewAreaHeight, layout.LineSpacing, dc)
	if err != nil {
		return err
	}
	defer CloseFontFace(reviewFace)
	reviewLines, reviewHeight := WrappedTextMetrics(dc, reviewFace, data.Text, contentWidth, layout.LineSpacing)
	reviewTop := reviewTopBase
	if reviewHeight < reviewAreaHeight {
		reviewTop = reviewTopBase + (reviewAreaHeight-reviewHeight)/2
	}
	DrawTextColored(strings.Join(reviewLines, "\n"), reviewFace, textX, reviewTop, contentWidth, layout.LineSpacing, color.NRGBA{21, 30, 45, 255}, dc)

	authorFace, err := LoadFontFace(data.AuthorFont, layout.AuthorFontSize-6)
	if err != nil {
		return err
	}
	defer CloseFontFace(authorFace)
	dc.SetFontFace(authorFace)
	dc.SetColor(palette.Accent)
	dc.DrawStringAnchored(data.Name, textX, cardY+cardH-120, 0, 0.5)

	accentUnderlineW := math.Min(contentWidth, 320)
	dc.SetColor(palette.Accent)
	dc.DrawRoundedRectangle(textX, cardY+cardH-92, accentUnderlineW, 6, 3)
	dc.Fill()

	return nil
}
