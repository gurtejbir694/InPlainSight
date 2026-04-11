package engine

import (
	"bytes"
	"fmt"
	"inplainsight/internal/parser"
)

// RepairFile attempts to fix structural issues (Missing markers or Overlays).
func (e *StegoEngine) RepairFile(file *parser.ParsedFile) ([]byte, error) {
	if file == nil || len(file.RawData) == 0 {
		return nil, fmt.Errorf("no data provided for repair")
	}

	data := file.RawData

	if file.Type == "PNG Image" {
		// PNG IEND chunk (12 bytes)
		iendMarker := []byte("\x00\x00\x00\x00IEND\xae\x42\x60\x82")
		iendPos := bytes.Index(data, iendMarker)

		if iendPos == -1 {
			// Case: Marker missing (Truncated) -> Append it
			return append(data, iendMarker...), nil
		} else {
			// Case: Marker exists but data follows (Overlay) -> Truncate it
			endOfFile := iendPos + len(iendMarker)
			if endOfFile < len(data) {
				return data[:endOfFile], nil
			}
		}

	} else if file.Type == "JPEG Image" {
		// JPEG End of Image (2 bytes)
		eoiMarker := []byte{0xFF, 0xD9}
		eoiPos := bytes.LastIndex(data, eoiMarker)

		if eoiPos == -1 {
			// Case: EOI missing -> Append it
			return append(data, eoiMarker...), nil
		} else {
			// Case: Trailing data after last EOI -> Truncate it
			endOfFile := eoiPos + len(eoiMarker)
			if endOfFile < len(data) {
				return data[:endOfFile], nil
			}
		}
	}

	return data, nil
}
