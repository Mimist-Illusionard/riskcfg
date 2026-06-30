package parser

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/Mimist-Illusionard/riskcfg/internal/cfgtree"
)

// Parse parses file by path and returns structure of cfgtree.Node
// uses parser implementations like ParserYAML or ParserJSON
// for handling parsing logic
func Parse(path string) (*cfgtree.Node, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	switch {
	case strings.HasSuffix(path, ".yaml") || strings.HasSuffix(path, ".yml"):
		return ParseYAML(data)
	case strings.HasSuffix(path, ".json"):
		return ParseJSON(data)
	default:
		return nil, fmt.Errorf("unsupported file format: %s", path)
	}
}

// ParseBytes parses file by path and returns structure of cfgtree.Node
func ParseBytes(data []byte) (*cfgtree.Node, error) {
	trimmed := bytes.TrimSpace(data)

	if len(trimmed) == 0 {
		return nil, errors.New("empty config")
	}

	if trimmed[0] == '{' {
		return ParseJSON(data)
	}

	return ParseYAML(data)
}
