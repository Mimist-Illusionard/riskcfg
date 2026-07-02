package rules

import (
	"github.com/Mimist-Illusionard/riskcfg/internal/problem"
	"github.com/Mimist-Illusionard/riskcfg/internal/tree"
)

// Rule is an interface for describing Rule implementation
// Rule.Description and Rule.Recommendation used for creating problem.Problem
// and Check method itself used for finding problems by iterating all tree.Node's
type Rule interface {
	ID() string
	Description() string
	Recommendation() string
	Check(node *tree.Node) []problem.Problem
}
