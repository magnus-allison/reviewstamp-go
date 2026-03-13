package styles

import (
	"fmt"
	"sort"
	"strings"
	"sync"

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

func AvailableFonts() []string {
	names := make([]string, 0, len(fontSources))
	for name := range fontSources {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func FontExists(name string) bool {
	fontName := strings.ToLower(strings.TrimSpace(name))
	if fontName == "" {
		fontName = DefaultFontName
	}
	_, ok := fontSources[fontName]
	return ok
}

func LoadFontFace(name string, size float64) (font.Face, error) {
	fontName := strings.ToLower(strings.TrimSpace(name))
	if fontName == "" {
		fontName = DefaultFontName
	}

	data, ok := fontSources[fontName]
	if !ok {
		return nil, fmt.Errorf("unknown font %q; available fonts: %s", name, strings.Join(AvailableFonts(), ", "))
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

func CloseFontFace(face font.Face) {
	if closer, ok := face.(interface{ Close() error }); ok {
		_ = closer.Close()
	}
}
