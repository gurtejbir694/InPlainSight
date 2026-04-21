package main

import (
	"bytes"
	"encoding/base64"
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
	spectro := flag.Bool("spectro", false, "Generate a frequency spectrogram for audio files")
	flag.Parse()

	if len(flag.Args()) < 1 {
		fmt.Println("Usage: ips-cli [-repair] [-spectro] <filename>")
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
			&parser.MP3Parser{},
			&parser.WAVParser{},
		},
		Analyzers: []analyze.StegoAnalyzer{
			&analyze.LSBAnalyzer{},
			&analyze.EntropyAnalyzer{},
			&analyze.HeaderAnalyzer{},
			&analyze.ExifAnalyzer{},
			&analyze.ID3Analyzer{},
			&analyze.AudioLSBAnalyzer{},
		},
	}

	// 4. Run Analysis
	// We use bytes.NewReader because eng.Run expects an io.Reader
	result, err := eng.Run(filename, bytes.NewReader(inputData))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Analysis Error: %v\n", err)
		os.Exit(1)
	}

	if *spectro && strings.Contains(result.FileType, "Audio") {
		var pcmData []byte
		var decodeErr error

		if strings.Contains(result.FileType, "WAV") && len(inputData) > 44 {
			pcmData = inputData[44:]
		} else if strings.Contains(result.FileType, "MP3") {
			pcmData, decodeErr = analyze.MP3ToPCM(inputData)
		}

		if decodeErr == nil && len(pcmData) > 0 {
			specBase64, specErr := analyze.GenerateSpectrogram(pcmData)
			if specErr == nil {
				decoded, _ := base64.StdEncoding.DecodeString(specBase64)
				outputName := strings.TrimSuffix(filename, filepath.Ext(filename)) + "_spectrogram.png"
				os.WriteFile(outputName, decoded, 0644)

				if result.Metadata == nil {
					result.Metadata = make(map[string]string)
				}
				result.Metadata["spectrogram_status"] = "Success: Saved to " + outputName
			}
		}
	}
	// 5. Handle Repair Logic
	if *repair {
		ext := filepath.Ext(filename)
		var activeParser parser.FileParser

		// 1. Find the correct parser using the extension
		for _, p := range eng.Parsers {
			if p.CanHandle(ext) {
				activeParser = p
				break
			}
		}

		if activeParser == nil {
			if result.Metadata == nil {
				result.Metadata = make(map[string]string)
			}
			result.Metadata["repair_status"] = "Error: No parser found for extension " + ext
		} else {
			// 2. Convert []byte to io.Reader using bytes.NewReader
			parsedFile, parseErr := activeParser.Parse(bytes.NewReader(inputData))

			if parseErr == nil {
				repairedBytes, repairErr := eng.RepairFile(parsedFile)
				if repairErr == nil {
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
			} else {
				result.Metadata["repair_status"] = "Parse failed: " + parseErr.Error()
			}
		}
	}
	// 6. Final JSON Output
	output, _ := json.MarshalIndent(result, "", "  ")
	fmt.Println(string(output))
}
