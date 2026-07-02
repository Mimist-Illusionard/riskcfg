package tree

import (
	"context"
	"fmt"
)

// Build Node with all children recursively
func Build(ctx context.Context, path, key string, value any) *Node {
	if err := ctx.Err(); err != nil {
		return nil
	}

	node := &Node{
		Path:  path,
		Key:   key,
		Value: value,
		Kind:  kind(value),
	}

	switch v := value.(type) {
	case map[string]any:
		for childk, childv := range v {
			childPath := childk
			if path != "" {
				childPath = path + "/" + childPath
			}

			child := Build(ctx, childPath, childk, childv)
			node.Children = append(node.Children, child)
		}
	case []any:
		for childk, childv := range v {
			childPath := fmt.Sprintf("%s[%d]", path, childk)
			child := Build(ctx, childPath, "", childv)
			node.Children = append(node.Children, child)
		}
	}

	return node
}

func kind(value any) Kind {
	switch value.(type) {
	case map[string]any:
		return KindObject
	case []any:
		return KindArray
	case string:
		return KindString
	case bool:
		return KindBool
	case int, int64, float64:
		return KindNumber
	case nil:
		return KindNull
	default:
		return KindString
	}
}
