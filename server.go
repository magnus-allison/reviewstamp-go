//go:build !cli
// +build !cli

package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const (
	publicDir    = "public"
	generatedDir = "public/generated"
)

type sampleImage struct {
	fileName string
	review   Review
}

func main() {
	if err := ensureGeneratedImages(); err != nil {
		log.Fatalf("generate sample images: %v", err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	addr := ":" + port
	log.Printf("Serving on http://localhost%s", addr)
	log.Printf("Serving files from %s", publicDir)

	fileServer := http.FileServer(http.Dir(publicDir))
	mux := http.NewServeMux()
	mux.Handle("/", fileServer)

	server := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}

func ensureGeneratedImages() error {
	if err := os.MkdirAll(generatedDir, 0o755); err != nil {
		return fmt.Errorf("create generated directory: %w", err)
	}

	samples := []sampleImage{
		{
			fileName: "review-aurora.png",
			review: Review{
				Name:       "Maya, Aurora Analytics",
				Stars:      5,
				Text:       "We shipped our landing page in a day, and the assets looked like they came from a design studio. The gradients and typography were dialed in without any edits.",
				ReviewFont: "medium",
				AuthorFont: "smallcaps",
				Background: "151",
			},
		},
		{
			fileName: "review-riverstone.png",
			review: Review{
				Name:       "Luca, Riverstone Coffee",
				Stars:      4,
				Text:       "Our product shots finally match the vibe of the shop. The generator keeps the light soft, adds depth, and still feels natural.",
				ReviewFont: "regular",
				AuthorFont: "italic",
				Background: "271",
			},
		},
		{
			fileName: "review-horizon.png",
			review: Review{
				Name:       "Priya, Horizon Labs",
				Stars:      5,
				Text:       "The visuals land right between cinematic and clean. The team uses the posters for product launches and social teasers without extra retouching.",
				ReviewFont: "bold",
				AuthorFont: "mediumitalic",
				Background: "501",
			},
		},
	}

	for _, sample := range samples {
		outputPath := filepath.Join(generatedDir, sample.fileName)
		if _, err := os.Stat(outputPath); err == nil {
			continue
		} else if err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("stat %s: %w", outputPath, err)
		}

		review := sample.review
		review.Layout.OutputPath = outputPath
		review.Normalize()
		if err := review.Validate(); err != nil {
			return fmt.Errorf("validate %s: %w", sample.fileName, err)
		}

		if _, err := CreatePoster(review); err != nil {
			return fmt.Errorf("create poster %s: %w", sample.fileName, err)
		}
	}

	return nil
}
