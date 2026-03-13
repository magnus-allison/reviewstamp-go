package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"

	"github.com/fogleman/gg"

	"golang-media/styles"
)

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
	palette := styles.ExtractAccentPalette(backgroundImage)
	dc := gg.NewContext(layout.Width, layout.Height)
	dc.Push()
	dc.DrawRoundedRectangle(0, 0, float64(layout.Width), float64(layout.Height), layout.OverlayRadius+10)
	dc.Clip()
	drawCoverImage(dc, backgroundImage, layout.Width, layout.Height)
	drawAmbientBackdrop(dc, layout)
	dc.Pop()

	card := styles.CardData{
		Name:       review.Name,
		Stars:      review.Stars,
		Text:       review.Text,
		ReviewFont: review.ReviewFont,
		AuthorFont: review.AuthorFont,
		Layout:     layout,
		Palette:    palette,
	}
	if err := styles.RenderCard(review.Style, dc, card); err != nil {
		return "", err
	}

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

func drawAmbientBackdrop(dc *gg.Context, layout styles.PosterLayout) {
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
