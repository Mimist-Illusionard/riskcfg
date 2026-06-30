package parser

import (
	"encoding/json"

	"github.com/Mimist-Illusionard/riskcfg/internal/cfgtree"
)

// ParseJSON parses data from .json file
func ParseJSON(data []byte) (*cfgtree.Node, error) {
	var raw any
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}

	tree := cfgtree.Build("", "", raw)
	return tree, nil
}
