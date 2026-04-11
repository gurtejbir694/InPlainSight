package parser

import (
	"bytes"
	"fmt"
	"io"
)

type ParsedFile struct {
	Type     string
	RawData  []byte
	Metadata map[string]string
}

type FileParser interface {
	CanHandle(ext string) bool
	Parse(reader io.Reader) (*ParsedFile, error)
}

// MasterParser is a helper to find the right sub-parser
type MasterParser struct {
	Parsers []FileParser
}

// NewParser creates a new MasterParser with default PNG/JPEG support
func NewParser() *MasterParser {
	return &MasterParser{
		Parsers: []FileParser{
			&PNGParser{},
			&JPEGParser{},
		},
	}
}

// Parse helper for the CLI to convert raw bytes into a ParsedFile
func (m *MasterParser) Parse(data []byte) (*ParsedFile, error) {
	if len(data) < 4 {
		return nil, fmt.Errorf("file is too small to be valid image")
	}

	if data[0] == 0x89 && data[1] == 0x50 {
		p := &PNGParser{}
		return p.Parse(bytes.NewReader(data))
	}

	if data[0] == 0xFF && data[1] == 0xD8 {
		p := &JPEGParser{}
		return p.Parse(bytes.NewReader(data))
	}
	return nil, fmt.Errorf("unsupported or unrecognized file format")
}
