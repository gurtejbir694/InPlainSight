package main

import (
	"encoding/json"
	"fmt"
	_ "image/png"
	"inplainsight/internal/analyze"
	"inplainsight/internal/engine"
	"inplainsight/internal/parser"
	"os"
)

func main() {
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

	if len(os.Args) < 2 {
		fmt.Println("Usage: cat <file> | ips-cli <filename.ext>")
		return
	}
	filename := os.Args[1]

	stat, _ := os.Stdin.Stat()
	if (stat.Mode() & os.ModeCharDevice) != 0 {
		fmt.Fprintf(os.Stderr, "Error: No data piped to stdin\n")
		fmt.Fprintf(os.Stderr, "Usage: cat %s | ips-cli %s\n", filename, filename)
		os.Exit(1)
	}

	result, err := eng.Run(filename, os.Stdin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	output, _ := json.MarshalIndent(result, "", "  ")
	fmt.Println(string(output))
}
