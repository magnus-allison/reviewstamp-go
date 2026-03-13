package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"strings"
	"sync"

	"github.com/fogleman/gg"
	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
	"golang.org/x/image/font"
)

type rasterCacheKey struct {
	path string
	size int
}

var (
	rasterCacheMu sync.RWMutex
	rasterCache   = map[rasterCacheKey]image.Image{}
)

func rasterizeSVG(path string, w, h int) (image.Image, error) {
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

func drawStars(dc *gg.Context, filled int, total int, x, y float64, layout PosterLayout) error {
	return drawStarsSized(dc, filled, total, x, y, layout.StarSize, layout.StarGap, layout.StarFullSVG, layout.StarEmptySVG)
}

func drawStarsSized(dc *gg.Context, filled int, total int, x, y float64, starSize int, starGap int, fullStarSVG string, emptyStarSVG string) error {
	fullStar, err := rasterizeSVG(fullStarSVG, starSize, starSize)
	if err != nil {
		return err
	}
	emptyStar, err := rasterizeSVG(emptyStarSVG, starSize, starSize)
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

func CreatePoster(review Review) (string, error) {
	layout := review.EffectiveLayout()

	backgroundPath, err := resolveBackgroundPath(layout.BackgroundDir, review.Background)
	if err != nil {
		return "", err
	}

	backgroundImage, err := loadBackgroundImage(backgroundPath)
	if err != nil {
		return "", err
	}
	palette := extractAccentPalette(backgroundImage)
	dc := gg.NewContext(layout.Width, layout.Height)
	dc.Push()
	dc.DrawRoundedRectangle(0, 0, float64(layout.Width), float64(layout.Height), layout.OverlayRadius+10)
	dc.Clip()
	drawCoverImage(dc, backgroundImage, layout.Width, layout.Height)
	drawAmbientBackdrop(dc, layout)
	dc.Pop()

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

	kickerFace, err := loadFontFace("smallcaps", 28)
	if err != nil {
		return "", err
	}
	defer closeFontFace(kickerFace)
	drawLabelPill(dc, "Customer Review", kickerFace, textX, headerY, palette.PillFill, palette.PillStroke, palette.PillText)

	scoreFace, err := loadFontFace("medium", 34)
	if err != nil {
		return "", err
	}
	defer closeFontFace(scoreFace)
	scoreLabel := fmt.Sprintf("%d/5", review.Stars)
	scoreW, _ := measureString(dc, scoreFace, scoreLabel)
	starBlockWidth := float64((5 * 28) + (4 * 8))
	ratingPillW := 28 + starBlockWidth + 24 + scoreW + 34
	ratingPillX := cardX + cardW - ratingPillW - 70
	ratingPillH := 78.0
	drawInfoPill(dc, ratingPillX, headerY, ratingPillW, ratingPillH, 32, color.NRGBA{17, 24, 39, 212}, color.NRGBA{255, 255, 255, 36})
	starY := headerY + (ratingPillH-28)/2 - 1
	if err := drawStarsSized(dc, review.Stars, maxStars, ratingPillX+28, starY, 28, 8, layout.StarFullSVG, layout.StarEmptySVG); err != nil {
		return "", err
	}
	dc.SetFontFace(scoreFace)
	dc.SetColor(color.NRGBA{255, 248, 236, 255})
	dc.DrawStringAnchored(scoreLabel, ratingPillX+ratingPillW-26, headerY+ratingPillH/2-10, 1, 0.5)

	quoteFace, err := loadFontFace("bold", 214)
	if err != nil {
		return "", err
	}
	defer closeFontFace(quoteFace)
	dc.SetFontFace(quoteFace)
	dc.SetColor(palette.Accent)
	dc.DrawStringAnchored("“", textX-8, cardY+228, 0, 0.5)
	dc.SetColor(palette.Accent)
	dc.DrawRoundedRectangle(textX-34, cardY+162, 8, 112, 4)
	dc.Fill()

	reviewFace, err := fitTextFace(review.ReviewFont, review.Text, layout.ReviewFontSize, layout.ReviewMinFontSize, contentWidth, reviewAreaHeight, layout.LineSpacing, dc)
	if err != nil {
		return "", err
	}
	defer closeFontFace(reviewFace)
	reviewLines, reviewHeight := wrappedTextMetrics(dc, reviewFace, review.Text, contentWidth, layout.LineSpacing)
	reviewTop := reviewTopBase
	if reviewHeight < reviewAreaHeight {
		reviewTop = reviewTopBase + (reviewAreaHeight-reviewHeight)/2
	}
	drawText(strings.Join(reviewLines, "\n"), reviewFace, textX, reviewTop, contentWidth, layout.LineSpacing, dc)

	authorFace, err := loadFontFace(review.AuthorFont, layout.AuthorFontSize)
	if err != nil {
		return "", err
	}
	defer closeFontFace(authorFace)
	drawAuthorName(dc, review.Name, authorFace, textX, cardY+cardH-176, palette.Accent)

	if err := savePosterImage(layout.OutputPath, dc.Image()); err != nil {
		return "", err
	}

	return layout.OutputPath, nil
}

func drawCoverImage(dc *gg.Context, img image.Image, targetWidth int, targetHeight int) {
	bounds := img.Bounds()
	imgWidth := float64(bounds.Dx())
	imgHeight := float64(bounds.Dy())
	if imgWidth == 0 || imgHeight == 0 {
		return
	}

	scale := math.Max(float64(targetWidth)/imgWidth, float64(targetHeight)/imgHeight)
	scaledWidth := imgWidth * scale
	scaledHeight := imgHeight * scale
	x := (float64(targetWidth) - scaledWidth) / 2
	y := (float64(targetHeight) - scaledHeight) / 2

	dc.Push()
	dc.Translate(x, y)
	dc.Scale(scale, scale)
	dc.DrawImage(img, 0, 0)
	dc.Pop()
}

func wrappedTextMetrics(dc *gg.Context, face font.Face, text string, maxWidth float64, lineSpacing float64) ([]string, float64) {
	dc.SetFontFace(face)
	lines := dc.WordWrap(text, maxWidth)
	joined := strings.Join(lines, "\n")
	_, height := dc.MeasureMultilineString(joined, lineSpacing)
	return lines, height
}

func fitReviewFace(fontName string, text string, layout PosterLayout, dc *gg.Context) (font.Face, error) {
	maxWidth := float64(layout.Width) - (2 * layout.TextMarginX)
	return fitTextFace(fontName, text, layout.ReviewFontSize, layout.ReviewMinFontSize, maxWidth, layout.ReviewMaxHeight, layout.LineSpacing, dc)
}

func fitTextFace(fontName string, text string, startSize float64, minSize float64, maxWidth float64, maxHeight float64, lineSpacing float64, dc *gg.Context) (font.Face, error) {
	for size := startSize; size >= minSize; size -= 2 {
		face, err := loadFontFace(fontName, size)
		if err != nil {
			return nil, err
		}
		_, height := wrappedTextMetrics(dc, face, text, maxWidth, lineSpacing)
		if height <= maxHeight {
			return face, nil
		}
		closeFontFace(face)
	}

	face, err := loadFontFace(fontName, minSize)
	if err != nil {
		return nil, err
	}
	return face, nil
}

func drawAmbientBackdrop(dc *gg.Context, layout PosterLayout) {
	w := float64(layout.Width)
	h := float64(layout.Height)

	base := gg.NewLinearGradient(0, 0, w, h)
	base.AddColorStop(0, color.NRGBA{12, 16, 28, 48})
	base.AddColorStop(0.52, color.NRGBA{34, 21, 36, 88})
	base.AddColorStop(1, color.NRGBA{102, 49, 22, 42})
	dc.SetFillStyle(base)
	dc.DrawRectangle(0, 0, w, h)
	dc.Fill()

	glow := gg.NewRadialGradient(w*0.82, h*0.2, 60, w*0.82, h*0.2, w*0.55)
	glow.AddColorStop(0, color.NRGBA{255, 214, 143, 74})
	glow.AddColorStop(1, color.NRGBA{255, 214, 143, 0})
	dc.SetFillStyle(glow)
	dc.DrawRectangle(0, 0, w, h)
	dc.Fill()

	vignette := gg.NewRadialGradient(w*0.5, h*0.48, w*0.1, w*0.5, h*0.48, w*0.82)
	vignette.AddColorStop(0, color.NRGBA{0, 0, 0, 0})
	vignette.AddColorStop(1, color.NRGBA{4, 8, 18, 96})
	dc.SetFillStyle(vignette)
	dc.DrawRectangle(0, 0, w, h)
	dc.Fill()
}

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
	labelWidth, labelHeight := measureString(dc, face, displayLabel)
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

func measureString(dc *gg.Context, face font.Face, text string) (float64, float64) {
	dc.SetFontFace(face)
	return dc.MeasureString(text)
}

func savePosterImage(path string, img image.Image) error {
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create output image: %w", err)
	}
	defer file.Close()

	encoder := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := encoder.Encode(file, img); err != nil {
		return fmt.Errorf("save poster: %w", err)
	}
	return nil
}
