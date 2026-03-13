package styles

import (
	"fmt"
	"strings"

	"github.com/fogleman/gg"
)

const (
	DefaultFontName = "regular"
	MaxStars        = 5

	StyleOne   = "style-one"
	StyleTwo   = "style-two"
	StyleThree = "style-three"
)

type CardData struct {
	Name       string
	Stars      int
	Text       string
	ReviewFont string
	AuthorFont string
	Layout     PosterLayout
	Palette    AccentPalette
}

type CardStyle interface {
	ID() string
	Render(dc *gg.Context, data CardData) error
}

var styleRegistry = map[string]CardStyle{
	StyleOne:   styleOne{},
	StyleTwo:   styleTwo{},
	StyleThree: styleThree{},
}

func AvailableStyles() []string {
	return []string{StyleOne, StyleTwo, StyleThree}
}

func ResolveStyle(style string) string {
	style = strings.ToLower(strings.TrimSpace(style))
	if style == "" {
		return StyleOne
	}
	if _, ok := styleRegistry[style]; ok {
		return style
	}
	return StyleOne
}

func IsValidStyle(style string) bool {
	_, ok := styleRegistry[strings.ToLower(strings.TrimSpace(style))]
	return ok
}

func RenderCard(style string, dc *gg.Context, data CardData) error {
	resolved := ResolveStyle(style)
	renderer, ok := styleRegistry[resolved]
	if !ok {
		return fmt.Errorf("unknown style %q; available styles: %s", style, strings.Join(AvailableStyles(), ", "))
	}
	return renderer.Render(dc, data)
}
