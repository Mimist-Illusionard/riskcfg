package parser

import (
	"encoding/json"

	"github.com/Mimist-Illusionard/riskcfg/internal/tree"
)

// ParseJSON parses data from .json file
func ParseJSON(data []byte) (*tree.Node, error) {
	var raw any
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}

	tree := tree.Build("", "", raw)
	return tree, nil
}
