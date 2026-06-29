package cfgtree

import (
	"fmt"
	"strings"
)

type Kind string

const (
	KindObject Kind = "object"
	KindArray  Kind = "array"
	KindString Kind = "string"
	KindNumber Kind = "number"
	KindBool   Kind = "bool"
	KindNull   Kind = "null"
)

type Node struct {
	Path     string
	Key      string
	Value    any
	Kind     Kind
	Line     int
	Children []*Node
}

// String output clear and human-readable tree hierarchy
func (node *Node) String() string {
	if node == nil {
		return "<nil>"
	}

	var builder strings.Builder
	node.writeString(&builder, "", true)

	return builder.String()
}

func (node *Node) writeString(builder *strings.Builder, prefix string, isLast bool) {
	if node == nil {
		return
	}

	connector := "├── "
	nextPrefix := prefix + "│   "

	if isLast {
		connector = "└── "
		nextPrefix = prefix + "    "
	}

	builder.WriteString(prefix)
	builder.WriteString(connector)
	builder.WriteString(node.shortString())
	builder.WriteString("\n")

	for i, child := range node.Children {
		childIsLast := i == len(node.Children)-1
		child.writeString(builder, nextPrefix, childIsLast)
	}
}

func (node *Node) shortString() string {
	name := node.Key
	if name == "" {
		name = "<root>"
	}

	line := ""
	if node.Line > 0 {
		line = fmt.Sprintf(" line=%d", node.Line)
	}

	if len(node.Children) > 0 {
		return fmt.Sprintf("%s kind=%s path=%q%s", name, node.Kind, node.Path, line)
	}

	return fmt.Sprintf(
		"%s kind=%s path=%q value=%v%s",
		name,
		node.Kind,
		node.Path,
		node.Value,
		line,
	)
}
