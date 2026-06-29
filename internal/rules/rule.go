package rules

import (
	"github.com/Mimist-Illusionard/riskcfg/internal/cfgtree"
	"github.com/Mimist-Illusionard/riskcfg/internal/problem"
)

// Rule is an interface for describing Rule implementation
// Rule.Description and Rule.Recommendation used for creating problem.Problem
// and Check method itself used for finding problems by iterating all cfgtree.Node's
type Rule interface {
	ID() string
	Description() string
	Recommendation() string
	Check(node *cfgtree.Node) []problem.Problem
}
