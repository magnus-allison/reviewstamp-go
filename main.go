package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"image/color"
	"os"
	"strings"

	"github.com/fogleman/gg"

	"golang-media/styles"
)

const maxStars = styles.MaxStars

type Review struct {
	Name       string              `json:"name"`
	Stars      int                 `json:"stars"`
	Text       string              `json:"review"`
	ReviewFont string              `json:"reviewFont"`
	AuthorFont string              `json:"authorFont"`
	Background string              `json:"background"`
	Style      string              `json:"style"`
	Layout     styles.LayoutConfig `json:"layout"`
}

func (review *Review) Normalize() {
	review.Name = strings.TrimSpace(review.Name)
	review.Text = strings.TrimSpace(review.Text)
	review.Background = strings.TrimSpace(review.Background)
	review.ReviewFont = strings.ToLower(strings.TrimSpace(review.ReviewFont))
	if review.ReviewFont == "" {
		review.ReviewFont = styles.DefaultFontName
	}
	review.AuthorFont = strings.ToLower(strings.TrimSpace(review.AuthorFont))
	if review.AuthorFont == "" {
		review.AuthorFont = styles.DefaultFontName
	}
	review.Style = strings.ToLower(strings.TrimSpace(review.Style))
	if review.Style == "" {
		review.Style = styles.StyleOne
	}
	review.Layout.OutputPath = strings.TrimSpace(review.Layout.OutputPath)
	review.Layout.BackgroundDir = strings.TrimSpace(review.Layout.BackgroundDir)
}

func (review Review) Validate() error {
	if review.Name == "" {
		return errors.New("name is required")
	}
	if review.Text == "" {
		return errors.New("review text is required")
	}
	if review.Stars < 1 || review.Stars > maxStars {
		return fmt.Errorf("stars must be between 1 and %d", maxStars)
	}
	if !styles.IsValidStyle(review.Style) {
		return fmt.Errorf("unknown style %q; available styles: %s", review.Style, strings.Join(styles.AvailableStyles(), ", "))
	}
	if !styles.FontExists(review.ReviewFont) {
		return fmt.Errorf("unknown reviewFont %q; available fonts: %s", review.ReviewFont, strings.Join(styles.AvailableFonts(), ", "))
	}
	if !styles.FontExists(review.AuthorFont) {
		return fmt.Errorf("unknown authorFont %q; available fonts: %s", review.AuthorFont, strings.Join(styles.AvailableFonts(), ", "))
	}
	return nil
}

func (review Review) EffectiveLayout() styles.PosterLayout {
	layout := styles.DefaultLayout
	cfg := review.Layout

	if cfg.Width > 0 {
		layout.Width = cfg.Width
	}
	if cfg.Height > 0 {
		layout.Height = cfg.Height
	}
	if cfg.OutputPath != "" {
		layout.OutputPath = cfg.OutputPath
	}
	if cfg.BackgroundDir != "" {
		layout.BackgroundDir = cfg.BackgroundDir
	}
	if cfg.OverlayMargin > 0 {
		layout.OverlayMargin = cfg.OverlayMargin
	}
	if cfg.OverlayRadius > 0 {
		layout.OverlayRadius = cfg.OverlayRadius
	}
	if cfg.OverlayOpacity > 0 {
		layout.OverlayOpacity = cfg.OverlayOpacity
	}
	if cfg.TextMarginX > 0 {
		layout.TextMarginX = cfg.TextMarginX
	}
	if cfg.StarsX > 0 {
		layout.StarsX = cfg.StarsX
	}
	if cfg.StarsY > 0 {
		layout.StarsY = cfg.StarsY
	}
	if cfg.StarSize > 0 {
		layout.StarSize = cfg.StarSize
	}
	if cfg.StarGap > 0 {
		layout.StarGap = cfg.StarGap
	}
	if cfg.ReviewY > 0 {
		layout.ReviewY = cfg.ReviewY
	}
	if cfg.AuthorY > 0 {
		layout.AuthorY = cfg.AuthorY
	}
	if cfg.ReviewFontSize > 0 {
		layout.ReviewFontSize = cfg.ReviewFontSize
	}
	if cfg.ReviewMinFontSize > 0 {
		layout.ReviewMinFontSize = cfg.ReviewMinFontSize
	}
	if cfg.ReviewMaxHeight > 0 {
		layout.ReviewMaxHeight = cfg.ReviewMaxHeight
	}
	if cfg.AuthorFontSize > 0 {
		layout.AuthorFontSize = cfg.AuthorFontSize
	}
	if cfg.LineSpacing > 0 {
		layout.LineSpacing = cfg.LineSpacing
	}

	return layout
}

func loadReview(path string) (Review, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Review{}, fmt.Errorf("%s not found; create a JSON file with keys: name, stars, reviewFont, authorFont, background, style, layout", path)
		}
		return Review{}, err
	}

	var review Review
	if err := json.Unmarshal(data, &review); err != nil {
		return Review{}, fmt.Errorf("invalid JSON in %s: %w", path, err)
	}

	review.Normalize()
	if err := review.Validate(); err != nil {
		return Review{}, err
	}

	return review, nil
}

func drawOverlay(margin float64, radius float64, overlayColor color.Color, dc *gg.Context) {
	x := margin
	y := margin
	w := float64(dc.Width()) - (2.0 * margin)
	h := float64(dc.Height()) - (2.0 * margin)
	dc.SetColor(overlayColor)
	dc.DrawRoundedRectangle(x, y, w, h, radius)
	dc.Fill()
}
