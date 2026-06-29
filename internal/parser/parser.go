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

	//TODO(Ilya): Don't forger to implement json parser
	switch {
	case strings.HasSuffix(path, ".yaml") || strings.HasSuffix(path, ".yml"):
		return ParseYAML(data)

	default:
		return nil, fmt.Errorf("unsupported file format: %s", path)
	}
}

func ParseBytes(data []byte) (*cfgtree.Node, error) {
	trimmed := bytes.TrimSpace(data)

	if len(trimmed) == 0 {
		return nil, errors.New("empty config")
	}

	return ParseYAML(data)
}
