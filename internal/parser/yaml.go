package parser

import (
	"context"

	"github.com/Mimist-Illusionard/riskcfg/internal/tree"
	"go.yaml.in/yaml/v4"
)

// ParseYAML parses data from .yaml file
func ParseYAML(ctx context.Context, data []byte) (*tree.Node, error) {
	var raw any
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, err
	}

	tree := tree.Build(ctx, "", "", raw)
	return tree, nil
}
