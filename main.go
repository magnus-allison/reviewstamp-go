package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"image/color"
	"os"
	"sort"
	"strings"
	"sync"

	"github.com/fogleman/gg"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gobolditalic"
	"golang.org/x/image/font/gofont/goitalic"
	"golang.org/x/image/font/gofont/gomedium"
	"golang.org/x/image/font/gofont/gomediumitalic"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/gomonobold"
	"golang.org/x/image/font/gofont/gomonoitalic"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/gofont/gosmallcaps"
	"golang.org/x/image/font/gofont/gosmallcapsitalic"
	"golang.org/x/image/font/opentype"
)

const (
	defaultReviewPath = "review.json"
	defaultFontName   = "regular"
	maxStars          = 5
)

type Review struct {
	Name       string       `json:"name"`
	Stars      int          `json:"stars"`
	Text       string       `json:"review"`
	ReviewFont string       `json:"reviewFont"`
	AuthorFont string       `json:"authorFont"`
	Background string       `json:"background"`
	Layout     LayoutConfig `json:"layout"`
}

type LayoutConfig struct {
	Width             int     `json:"width"`
	Height            int     `json:"height"`
	OutputPath        string  `json:"output"`
	BackgroundDir     string  `json:"backgroundDir"`
	OverlayMargin     float64 `json:"overlayMargin"`
	OverlayRadius     float64 `json:"overlayRadius"`
	OverlayOpacity    float64 `json:"overlayOpacity"`
	TextMarginX       float64 `json:"textMarginX"`
	StarsX            float64 `json:"starsX"`
	StarsY            float64 `json:"starsY"`
	StarSize          int     `json:"starSize"`
	StarGap           int     `json:"starGap"`
	ReviewY           float64 `json:"reviewY"`
	AuthorY           float64 `json:"authorY"`
	ReviewFontSize    float64 `json:"reviewFontSize"`
	ReviewMinFontSize float64 `json:"reviewMinFontSize"`
	ReviewMaxHeight   float64 `json:"reviewMaxHeight"`
	AuthorFontSize    float64 `json:"authorFontSize"`
	LineSpacing       float64 `json:"lineSpacing"`
}

type PosterLayout struct {
	Width             int
	Height            int
	BackgroundDir     string
	OutputPath        string
	OverlayMargin     float64
	OverlayRadius     float64
	OverlayOpacity    float64
	TextMarginX       float64
	StarsX            float64
	StarsY            float64
	StarSize          int
	StarGap           int
	StarFullSVG       string
	StarEmptySVG      string
	ReviewY           float64
	AuthorY           float64
	ReviewFontSize    float64
	ReviewMinFontSize float64
	ReviewMaxHeight   float64
	AuthorFontSize    float64
	LineSpacing       float64
}

var defaultLayout = PosterLayout{
	Width:             1500,
	Height:            1500,
	BackgroundDir:     "backgrounds",
	OutputPath:        "review.png",
	OverlayMargin:     72,
	OverlayRadius:     40,
	OverlayOpacity:    0.62,
	TextMarginX:       108,
	StarsX:            108,
	StarsY:            168,
	StarSize:          96,
	StarGap:           18,
	StarFullSVG:       "star-full.svg",
	StarEmptySVG:      "star.svg",
	ReviewY:           430,
	AuthorY:           1246,
	ReviewFontSize:    78,
	ReviewMinFontSize: 36,
	ReviewMaxHeight:   680,
	AuthorFontSize:    58,
	LineSpacing:       1.28,
}

var fontSources = map[string][]byte{
	"regular":         goregular.TTF,
	"bold":            gobold.TTF,
	"italic":          goitalic.TTF,
	"bolditalic":      gobolditalic.TTF,
	"medium":          gomedium.TTF,
	"mediumitalic":    gomediumitalic.TTF,
	"mono":            gomono.TTF,
	"monobold":        gomonobold.TTF,
	"monoitalic":      gomonoitalic.TTF,
	"smallcaps":       gosmallcaps.TTF,
	"smallcapsitalic": gosmallcapsitalic.TTF,
}

var (
	parsedFonts   = map[string]*opentype.Font{}
	parsedFontsMu sync.Mutex
)

func main() {
	inputPath := defaultReviewPath
	if len(os.Args) > 1 {
		inputPath = os.Args[1]
	}

	review, err := loadReview(inputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading review data: %v\n", err)
		os.Exit(1)
	}

	outputPath, err := CreatePoster(review)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error generating poster: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Image saved as %s\n", outputPath)
}

func (review *Review) Normalize() {
	review.Name = strings.TrimSpace(review.Name)
	review.Text = strings.TrimSpace(review.Text)
	review.Background = strings.TrimSpace(review.Background)
	review.ReviewFont = strings.ToLower(strings.TrimSpace(review.ReviewFont))
	if review.ReviewFont == "" {
		review.ReviewFont = defaultFontName
	}
	review.AuthorFont = strings.ToLower(strings.TrimSpace(review.AuthorFont))
	if review.AuthorFont == "" {
		review.AuthorFont = defaultFontName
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
	if _, ok := fontSources[review.ReviewFont]; !ok {
		return fmt.Errorf("unknown reviewFont %q; available fonts: %s", review.ReviewFont, strings.Join(availableFonts(), ", "))
	}
	if _, ok := fontSources[review.AuthorFont]; !ok {
		return fmt.Errorf("unknown authorFont %q; available fonts: %s", review.AuthorFont, strings.Join(availableFonts(), ", "))
	}
	return nil
}

func (review Review) EffectiveLayout() PosterLayout {
	layout := defaultLayout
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
			return Review{}, fmt.Errorf("%s not found; create a JSON file with keys: name, stars, reviewFont, authorFont, background, layout", path)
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

func availableFonts() []string {
	names := make([]string, 0, len(fontSources))
	for name := range fontSources {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func loadFontFace(name string, size float64) (font.Face, error) {
	fontName := strings.ToLower(strings.TrimSpace(name))
	if fontName == "" {
		fontName = defaultFontName
	}

	data, ok := fontSources[fontName]
	if !ok {
		return nil, fmt.Errorf("unknown font %q; available fonts: %s", name, strings.Join(availableFonts(), ", "))
	}

	parsedFontsMu.Lock()
	parsedFont := parsedFonts[fontName]
	parsedFontsMu.Unlock()

	if parsedFont == nil {
		var err error
		parsedFont, err = opentype.Parse(data)
		if err != nil {
			return nil, fmt.Errorf("parse font %q: %w", fontName, err)
		}

		parsedFontsMu.Lock()
		parsedFonts[fontName] = parsedFont
		parsedFontsMu.Unlock()
	}

	face, err := opentype.NewFace(parsedFont, &opentype.FaceOptions{
		Size:    size,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		return nil, fmt.Errorf("create font face %q: %w", fontName, err)
	}
	return face, nil
}

func closeFontFace(face font.Face) {
	if closer, ok := face.(interface{ Close() error }); ok {
		_ = closer.Close()
	}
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

func drawText(text string, face font.Face, x float64, y float64, maxWidth float64, lineSpacing float64, dc *gg.Context) {
	dc.SetFontFace(face)
	dc.SetColor(color.NRGBA{5, 8, 15, 110})
	dc.DrawStringWrapped(text, x, y+3, 0, 0, maxWidth, lineSpacing, gg.AlignLeft)
	dc.SetColor(color.NRGBA{255, 249, 242, 255})
	dc.DrawStringWrapped(text, x, y, 0, 0, maxWidth, lineSpacing, gg.AlignLeft)
}
