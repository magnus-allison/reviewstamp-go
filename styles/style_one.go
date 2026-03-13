package styles

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	"github.com/fogleman/gg"
)

type styleOne struct{}

func (s styleOne) ID() string {
	return StyleOne
}

func (s styleOne) Render(dc *gg.Context, data CardData) error {
	layout := data.Layout
	palette := data.Palette

	cardMargin := math.Max(layout.OverlayMargin, 82)
	cardRadius := layout.OverlayRadius + 14
	cardX := cardMargin
	cardY := cardMargin
	cardW := float64(layout.Width) - (2 * cardMargin)
	cardH := float64(layout.Height) - (2 * cardMargin)
	textX := cardX + 88
	contentWidth := cardW - 176
	reviewTopBase := cardY + 338
	reviewAreaHeight := cardH - 610

	drawGlassCard(dc, cardX, cardY, cardW, cardH, cardRadius, layout.OverlayOpacity)
	drawDecorativeAccents(dc, cardX, cardY, cardW, cardH, cardRadius)

	headerY := cardY + 60

	kickerFace, err := LoadFontFace("smallcaps", 28)
	if err != nil {
		return err
	}
	defer CloseFontFace(kickerFace)
	drawLabelPill(dc, "Customer Review", kickerFace, textX, headerY, palette.PillFill, palette.PillStroke, palette.PillText)

	scoreFace, err := LoadFontFace("medium", 34)
	if err != nil {
		return err
	}
	defer CloseFontFace(scoreFace)
	scoreLabel := fmt.Sprintf("%d/%d", data.Stars, MaxStars)
	scoreW, _ := MeasureString(dc, scoreFace, scoreLabel)
	starBlockWidth := float64((5 * 28) + (4 * 8))
	ratingPillW := 28 + starBlockWidth + 24 + scoreW + 34
	ratingPillX := cardX + cardW - ratingPillW - 70
	ratingPillH := 78.0
	drawInfoPill(dc, ratingPillX, headerY, ratingPillW, ratingPillH, 32, color.NRGBA{17, 24, 39, 212}, color.NRGBA{255, 255, 255, 36})
	starY := headerY + (ratingPillH-28)/2 - 1
	if err := DrawStarsSized(dc, data.Stars, MaxStars, ratingPillX+28, starY, 28, 8, layout.StarFullSVG, layout.StarEmptySVG); err != nil {
		return err
	}
	dc.SetFontFace(scoreFace)
	dc.SetColor(color.NRGBA{255, 248, 236, 255})
	dc.DrawStringAnchored(scoreLabel, ratingPillX+ratingPillW-26, headerY+ratingPillH/2-10, 1, 0.5)

	quoteFace, err := LoadFontFace("bold", 214)
	if err != nil {
		return err
	}
	defer CloseFontFace(quoteFace)
	dc.SetFontFace(quoteFace)
	dc.SetColor(palette.Accent)
	dc.DrawStringAnchored("\u201c", textX-8, cardY+228, 0, 0.5)
	dc.SetColor(palette.Accent)
	dc.DrawRoundedRectangle(textX-34, cardY+162, 8, 112, 4)
	dc.Fill()

	reviewFace, err := FitTextFace(data.ReviewFont, data.Text, layout.ReviewFontSize, layout.ReviewMinFontSize, contentWidth, reviewAreaHeight, layout.LineSpacing, dc)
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
	drawAuthorName(dc, data.Name, authorFace, textX, cardY+cardH-176, palette.Accent)

	return nil
}
