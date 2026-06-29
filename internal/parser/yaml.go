package parser

import (
	"github.com/Mimist-Illusionard/riskcfg/internal/cfgtree"
	"go.yaml.in/yaml/v4"
)

// ParseYAML parses data from .yaml file
func ParseYAML(data []byte) (*cfgtree.Node, error) {
	var raw any
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, err
	}

	tree := cfgtree.Build("", "", raw)
	return tree, nil
}
