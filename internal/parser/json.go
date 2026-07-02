package parser

import (
	"context"
	"encoding/json"

	"github.com/Mimist-Illusionard/riskcfg/internal/tree"
)

// ParseJSON parses data from .json file
func ParseJSON(ctx context.Context, data []byte) (*tree.Node, error) {
	var raw any
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}

	tree := tree.Build(ctx, "", "", raw)
	return tree, nil
}
