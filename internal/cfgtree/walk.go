package cfgtree

func Walk(n *Node, visit func(n *Node)) {
	if n == nil {
		return
	}

	visit(n)

	for _, child := range n.Children {
		Walk(child, visit)
	}
}
