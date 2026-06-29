package rules

import (
	"github.com/Mimist-Illusionard/riskcfg/internal/cfgtree"
	"github.com/Mimist-Illusionard/riskcfg/internal/problem"
)

type Rule interface {
	Description() string
	Recommendation() string
	Check(node *cfgtree.Node) []problem.Problem
}
