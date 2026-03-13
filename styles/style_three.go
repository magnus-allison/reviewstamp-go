package styles

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	"github.com/fogleman/gg"
)

type styleThree struct{}

func (s styleThree) ID() string {
	return StyleThree
}

func (s styleThree) Render(dc *gg.Context, data CardData) error {
	layout := data.Layout
	palette := data.Palette

	margin := math.Max(layout.OverlayMargin, 80)
	cardRadius := layout.OverlayRadius + 30
	cardX := margin
	cardY := margin
	cardW := float64(layout.Width) - (2 * margin)
	cardH := float64(layout.Height) - (2 * margin)
	textX := cardX + 86
	contentWidth := cardW - 172
	reviewTopBase := cardY + 340
	reviewAreaHeight := cardH - 620

	base := gg.NewLinearGradient(cardX, cardY, cardX+cardW, cardY+cardH)
	base.AddColorStop(0, color.NRGBA{12, 16, 26, 228})
	base.AddColorStop(1, color.NRGBA{44, 30, 24, 220})
	dc.SetFillStyle(base)
	dc.DrawRoundedRectangle(cardX, cardY, cardW, cardH, cardRadius)
	dc.Fill()

	dc.SetColor(color.NRGBA{255, 255, 255, 26})
	dc.DrawRoundedRectangle(cardX+2, cardY+2, cardW-4, cardH-4, cardRadius-2)
	dc.Stroke()

	dc.Push()
	dc.DrawRoundedRectangle(cardX, cardY, cardW, cardH, cardRadius)
	dc.Clip()
	dc.SetColor(color.NRGBA{palette.Accent.R, palette.Accent.G, palette.Accent.B, 90})
	dc.MoveTo(cardX, cardY+cardH*0.32)
	dc.LineTo(cardX+cardW*0.72, cardY)
	dc.LineTo(cardX+cardW, cardY)
	dc.LineTo(cardX+cardW, cardY+cardH*0.32)
	dc.ClosePath()
	dc.Fill()

	dc.SetColor(color.NRGBA{255, 255, 255, 30})
	dc.DrawRectangle(cardX, cardY+cardH*0.55, cardW, 2)
	dc.Fill()
	dc.Pop()

	labelFace, err := LoadFontFace("smallcaps", 28)
	if err != nil {
		return err
	}
	defer CloseFontFace(labelFace)
	dc.SetFontFace(labelFace)
	dc.SetColor(color.NRGBA{255, 246, 236, 214})
	dc.DrawStringAnchored("LAUNCH EDITION", textX, cardY+86, 0, 0.5)

	badgeX := cardX + cardW - 170
	badgeY := cardY + 130
	dc.SetColor(color.NRGBA{10, 8, 6, 90})
	dc.DrawCircle(badgeX+10, badgeY+12, 86)
	dc.Fill()
	dc.SetColor(palette.Accent)
	dc.DrawCircle(badgeX, badgeY, 86)
	dc.Fill()

	dc.SetColor(color.NRGBA{20, 18, 16, 120})
	dc.DrawCircle(badgeX, badgeY+6, 86)
	dc.Stroke()

	if err := DrawStarsSized(dc, data.Stars, MaxStars, badgeX-58, badgeY-26, 22, 6, layout.StarFullSVG, layout.StarEmptySVG); err != nil {
		return err
	}

	scoreFace, err := LoadFontFace("bold", 38)
	if err != nil {
		return err
	}
	defer CloseFontFace(scoreFace)
	dc.SetFontFace(scoreFace)
	dc.SetColor(color.NRGBA{20, 16, 12, 230})
	dc.DrawStringAnchored(fmt.Sprintf("%d/%d", data.Stars, MaxStars), badgeX, badgeY+20, 0.5, 0.5)

	badgeLabelFace, err := LoadFontFace("smallcaps", 20)
	if err != nil {
		return err
	}
	defer CloseFontFace(badgeLabelFace)
	dc.SetFontFace(badgeLabelFace)
	dc.SetColor(color.NRGBA{28, 20, 16, 200})
	dc.DrawStringAnchored(strings.ToUpper("Top Rated"), badgeX, badgeY+52, 0.5, 0.5)

	reviewFace, err := FitTextFace(data.ReviewFont, data.Text, layout.ReviewFontSize-6, layout.ReviewMinFontSize, contentWidth, reviewAreaHeight, layout.LineSpacing, dc)
	if err != nil {
		return err
	}
	defer CloseFontFace(reviewFace)
	reviewLines, reviewHeight := WrappedTextMetrics(dc, reviewFace, data.Text, contentWidth, layout.LineSpacing)
	reviewTop := reviewTopBase
	if reviewHeight < reviewAreaHeight {
		reviewTop = reviewTopBase + (reviewAreaHeight-reviewHeight)/2
	}
	DrawText(strings.Join(reviewLines, "\n"), reviewFace, textX, reviewTop, contentWidth, layout.LineSpacing, dc)

	authorFace, err := LoadFontFace(data.AuthorFont, layout.AuthorFontSize)
	if err != nil {
		return err
	}
	defer CloseFontFace(authorFace)
	dc.SetFontFace(authorFace)
	dc.SetColor(color.NRGBA{255, 240, 224, 255})
	dc.DrawStringAnchored(data.Name, textX, cardY+cardH-140, 0, 0.5)

	dc.SetColor(color.NRGBA{palette.Accent.R, palette.Accent.G, palette.Accent.B, 200})
	dc.DrawRoundedRectangle(textX, cardY+cardH-112, 160, 6, 3)
	dc.Fill()

	return nil
}
