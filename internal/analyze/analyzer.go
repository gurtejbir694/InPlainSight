package analyze

import (
	"inplainsight/internal/models"
	"inplainsight/internal/parser"
)

type StegoAnalyzer interface {
	Name() string
	Analyze(file *parser.ParsedFile) ([]models.Finding, error)
}
