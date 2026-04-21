package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"github.com/gin-gonic/gin"
	"inplainsight/internal/analyze"
	"inplainsight/internal/engine"
	"inplainsight/internal/parser"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	r := gin.Default()

	// 1. Initialize Engine
	eng := &engine.StegoEngine{
		Parsers: []parser.FileParser{
			&parser.PNGParser{},
			&parser.JPEGParser{},
			&parser.MP3Parser{},
			&parser.WAVParser{},
		},
		Analyzers: []analyze.StegoAnalyzer{
			&analyze.LSBAnalyzer{},
			&analyze.ExifAnalyzer{},
			&analyze.EntropyAnalyzer{},
			&analyze.HeaderAnalyzer{},
			&analyze.ID3Analyzer{},
			&analyze.AudioLSBAnalyzer{},
		},
	}

	r.POST("/v1/analyze", func(c *gin.Context) {
		// Get file from multipart form
		fileHeader, err := c.FormFile("file")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "No file uploaded"})
			return
		}

		// Check query parameter: /v1/analyze?repair=true
		shouldRepair := c.DefaultQuery("repair", "false") == "true"
		shouldSpectro := c.DefaultQuery("spectro", "false") == "true"

		file, err := fileHeader.Open()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to open file"})
			return
		}
		defer file.Close()

		// Read data into memory so we can use it for both Analysis and Repair
		data, err := io.ReadAll(file)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read file"})
			return
		}

		// 2. Run Standard Analysis
		result, err := eng.Run(fileHeader.Filename, bytes.NewReader(data))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		// ---Spectrogram---
		if shouldSpectro && strings.Contains(result.FileType, "Audio") {
			var pcmData []byte
			var decodeErr error

			if strings.Contains(result.FileType, "WAV") && len(data) > 44 {
				pcmData = data[44:]
			} else if strings.Contains(result.FileType, "MP3") {
				pcmData, decodeErr = analyze.MP3ToPCM(data)
			}

			if decodeErr == nil && len(pcmData) > 0 {
				specBase64, specErr := analyze.GenerateSpectrogram(pcmData)
				if specErr == nil {
					// 1. Save to disk on the server
					decoded, _ := base64.StdEncoding.DecodeString(specBase64)
					outputName := "api_generated_" + strings.TrimSuffix(fileHeader.Filename, filepath.Ext(fileHeader.Filename)) + "_spectrogram.png"
					os.WriteFile(outputName, decoded, 0644)

					// 2. Update metadata instead of attaching the massive string
					if result.Metadata == nil {
						result.Metadata = make(map[string]string)
					}
					result.Metadata["spectrogram_artifact"] = outputName

					// 3. Ensure the JSON doesn't contain the raw base64 (removes terminal flood)
					result.Spectrogram = ""
				}
			}
		}

		// 3. Handle Repair / Sanitization Logic
		if shouldRepair {
			ext := filepath.Ext(fileHeader.Filename)
			var activeParser parser.FileParser

			for _, p := range eng.Parsers {
				if p.CanHandle(ext) {
					activeParser = p
					break
				}
			}

			if activeParser != nil {
				// Pass bytes.NewReader(data) to the Parse method
				parsed, parseErr := activeParser.Parse(bytes.NewReader(data))

				if parseErr == nil {
					repairedData, repairErr := eng.RepairFile(parsed)
					if repairErr == nil {
						if result.Metadata == nil {
							result.Metadata = make(map[string]string)
						}
						result.Metadata["repair_available"] = "true"
						result.Metadata["repaired_size_bytes"] = fmt.Sprintf("%d", len(repairedData))
						result.Metadata["sanitization_status"] = "Success: Structure cleaned/restored"

						// Optional: You could save the file on the server here too
						// os.WriteFile("api_repaired_"+fileHeader.Filename, repairedData, 0644)
					}
				}
			}
		}
		// 4. Return unified JSON result
		c.JSON(http.StatusOK, result)
	})

	r.Run(":8080")
}
