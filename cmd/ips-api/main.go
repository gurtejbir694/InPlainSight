package main

import (
	"inplainsight/internal/analyze"
	"inplainsight/internal/engine"
	"inplainsight/internal/parser"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// Initialize your engine just like in the CLI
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
		file, header, err := c.Request.FormFile("file")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "No file uploaded"})
			return
		}
		defer file.Close()

		// Run the engine (using the stream directly from the request)
		result, err := eng.Run(header.Filename, file)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, result)
	})

	r.Run(":8080") // Listen on port 8080
}
