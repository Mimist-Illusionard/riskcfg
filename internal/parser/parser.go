package parser

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/Mimist-Illusionard/riskcfg/internal/tree"
)

// Parse parses file by path and returns structure of tree.Node
// uses parser implementations like ParserYAML or ParserJSON
// for handling parsing logic
func Parse(ctx context.Context, path string) (*tree.Node, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	switch {
	case strings.HasSuffix(path, ".yaml") || strings.HasSuffix(path, ".yml"):
		return ParseYAML(ctx, data)
	case strings.HasSuffix(path, ".json"):
		return ParseJSON(ctx, data)
	default:
		return nil, fmt.Errorf("unsupported file format: %s", path)
	}
}

// ParseBytes parses file by path and returns structure of tree.Node
func ParseBytes(ctx context.Context, data []byte) (*tree.Node, error) {
	trimmed := bytes.TrimSpace(data)

	if len(trimmed) == 0 {
		return nil, errors.New("empty config")
	}

	if trimmed[0] == '{' {
		return ParseJSON(ctx, data)
	}

	return ParseYAML(ctx, data)
}
