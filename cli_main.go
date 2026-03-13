//go:build cli
// +build cli

package main

import (
	"fmt"
	"os"
)

const defaultReviewPath = "review.json"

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
