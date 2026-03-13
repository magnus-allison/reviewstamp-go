package styles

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

var DefaultLayout = PosterLayout{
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
