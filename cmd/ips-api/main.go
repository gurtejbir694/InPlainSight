package main

import (
	"bytes"
	"fmt"
	"inplainsight/internal/analyze"
	"inplainsight/internal/engine"
	"inplainsight/internal/parser"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// 1. Initialize Engine
	eng := &engine.StegoEngine{
		Parsers: []parser.FileParser{
			&parser.PNGParser{},
			&parser.JPEGParser{},
		},
		Analyzers: []analyze.StegoAnalyzer{
			&analyze.LSBAnalyzer{},
			&analyze.ExifAnalyzer{},
			&analyze.EntropyAnalyzer{},
			&analyze.HeaderAnalyzer{},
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

		// 3. Handle Repair / Sanitization Logic
		if shouldRepair {
			p := parser.NewParser()
			parsed, parseErr := p.Parse(data)

			if parseErr == nil {
				repairedData, repairErr := eng.RepairFile(parsed)
				if repairErr == nil {
					// Ensure Metadata map exists
					if result.Metadata == nil {
						result.Metadata = make(map[string]string)
					}

					// Add repair info to the JSON response
					result.Metadata["repair_available"] = "true"
					result.Metadata["repaired_size_bytes"] = fmt.Sprintf("%d", len(repairedData))
					result.Metadata["sanitization_status"] = "Success: Structure cleaned/restored"

					// In a professional API, you could return the repaired file
					// as a Base64 string or a separate download URL.
				}
			}
		}

		// 4. Return unified JSON result
		c.JSON(http.StatusOK, result)
	})

	r.Run(":8080")
}
