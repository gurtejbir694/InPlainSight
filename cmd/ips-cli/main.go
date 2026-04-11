package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"inplainsight/internal/analyze"
	"inplainsight/internal/engine"
	"inplainsight/internal/parser"
)

func main() {
	// 1. Define Flags
	repair := flag.Bool("repair", false, "Attempt to fix structural issues and save a new file")
	flag.Parse()

	if len(flag.Args()) < 1 {
		fmt.Println("Usage: ips-cli [-repair] <filename>")
		fmt.Println("Alternative: cat <file> | ips-cli <filename>")
		return
	}

	filename := flag.Args()[0]
	var inputData []byte
	var err error

	// 2. Handle Input (Detect if data is piped or read from file)
	stat, _ := os.Stdin.Stat()
	if (stat.Mode() & os.ModeCharDevice) == 0 {
		// Data is being piped (cat image.jpg | ips-cli)
		inputData, err = io.ReadAll(os.Stdin)
	} else {
		// Read directly from the file path provided
		inputData, err = os.ReadFile(filename)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
		os.Exit(1)
	}

	// 3. Initialize Engine
	eng := &engine.StegoEngine{
		Parsers: []parser.FileParser{
			&parser.PNGParser{},
			&parser.JPEGParser{},
		},
		Analyzers: []analyze.StegoAnalyzer{
			&analyze.LSBAnalyzer{},
			&analyze.EntropyAnalyzer{},
			&analyze.HeaderAnalyzer{},
			&analyze.ExifAnalyzer{},
		},
	}

	// 4. Run Analysis
	// We use bytes.NewReader because eng.Run expects an io.Reader
	result, err := eng.Run(filename, bytes.NewReader(inputData))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Analysis Error: %v\n", err)
		os.Exit(1)
	}

	// 5. Handle Repair Logic
	if *repair {
		// We need a ParsedFile object for the repair logic
		p := parser.NewParser()
		parsedFile, parseErr := p.Parse(inputData)

		if parseErr == nil {
			repairedBytes, repairErr := eng.RepairFile(parsedFile)
			if repairErr == nil {
				// Generate new filename: image.jpg -> image_repaired.jpg
				ext := filepath.Ext(filename)
				newPath := strings.TrimSuffix(filename, ext) + "_repaired" + ext

				err = os.WriteFile(newPath, repairedBytes, 0644)
				if err == nil {
					result.Metadata["repair_status"] = "Success: Saved to " + newPath
				} else {
					result.Metadata["repair_status"] = "Error saving file: " + err.Error()
				}
			} else {
				result.Metadata["repair_status"] = "Repair failed: " + repairErr.Error()
			}
		}
	}

	// 6. Final JSON Output
	output, _ := json.MarshalIndent(result, "", "  ")
	fmt.Println(string(output))
}
