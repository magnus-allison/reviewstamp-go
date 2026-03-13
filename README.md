# reviewstamp-go

Super fast Go image generator for turning reviews into images ready to post to social platforms.

<img width="969" height="686" alt="Screenshot 2026-03-12 at 19 36 23" src="https://github.com/user-attachments/assets/1751c529-0db9-4662-b102-d3a7d425be5e" />

It renders:

- a full-bleed background image
- a styled review card
- star rating
- review copy
- author name

## Requirements

- Go 1.22+ should be fine for this project

## Run

Use the default sample input:

```bash
env GOCACHE=$(pwd)/.gocache go run .
```

Use a custom JSON file:

```bash
env GOCACHE=$(pwd)/.gocache go run . path/to/review.json
```

The generated image is written to `review.png` by default.

## Input format

Example:

```json
{
	"name": "Mike Smith",
	"stars": 4,
	"reviewFont": "bold",
	"authorFont": "italic",
	"review": "The product is good, but it could be improved in terms of durability.",
	"background": "652"
}
```

<img width="1500" height="1500" alt="review" src="https://github.com/user-attachments/assets/36807dfa-52ea-4789-8238-245c1aa5281f" />

Supported fields:

- `name`: author name
- `stars`: number from `1` to `5`
- `review`: review text
- `reviewFont`: optional embedded font name
- `authorFont`: optional embedded font name
- `background`: optional background id, filename, or path fragment
- `layout`: optional overrides for output size, spacing, font sizes, output path, and background directory

## Fonts

Built-in font names:

- `regular`
- `bold`
- `italic`
- `bolditalic`
- `medium`
- `mediumitalic`
- `mono`
- `monobold`
- `monoitalic`
- `smallcaps`
- `smallcapsitalic`

## Assets

- Background images live in `backgrounds/`
- Star SVG assets are `star.svg` and `star-full.svg`

## Build

```bash
env GOCACHE=$(pwd)/.gocache go build ./...
```
