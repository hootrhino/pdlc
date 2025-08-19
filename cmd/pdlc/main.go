package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/hootrhino/pdlc/internal/gen"
	"github.com/hootrhino/pdlc/internal/pdl"
)

func main() {
	// Parse command line flags
	inputFile := flag.String("in", "", "Input PDL file path")
	languages := flag.String("lang", "go", "Target languages (comma-separated: go,c)")
	outputDir := flag.String("out", ".", "Output directory")

	flag.Parse()

	// Validate input
	if *inputFile == "" {
		fmt.Println("Error: Input file is required (--in)")
		flag.Usage()
		os.Exit(1)
	}

	// Read input file
	content, err := os.ReadFile(*inputFile)
	if err != nil {
		fmt.Printf("Error reading input file: %v\n", err)
		os.Exit(1)
	}

	// Parse PDL content
	protocol, err := pdl.Parse(string(content))
	if err != nil {
		fmt.Printf("Error parsing PDL: %v\n", err)
		os.Exit(1)
	}

	// Determine target languages
	targets := strings.Split(*languages, ",")

	// Generate code for each target language
	for _, target := range targets {
		switch strings.TrimSpace(target) {
		case "go":
			if err := gen.GenerateGo(protocol, *outputDir); err != nil {
				fmt.Printf("Error generating Go code: %v\n", err)
				os.Exit(1)
			}
			fmt.Println("Go code generated successfully")

		case "c":
			if err := gen.GenerateC(protocol, *outputDir); err != nil {
				fmt.Printf("Error generating C code: %v\n", err)
				os.Exit(1)
			}
			fmt.Println("C code generated successfully")

		default:
			fmt.Printf("Warning: Unknown target language '%s'\n", target)
		}
	}
}
