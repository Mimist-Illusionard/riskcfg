package scanner

import (
	"sort"

	"github.com/Mimist-Illusionard/riskcfg/internal/cfgtree"
	"github.com/Mimist-Illusionard/riskcfg/internal/problem"
	"github.com/Mimist-Illusionard/riskcfg/internal/rules"
)

// Scan cfgtree.Node and filter founded problems by problem.Severity (HIGH, MEDIUM, LOW)
func Scan(r *rules.Registry, tree *cfgtree.Node) []problem.Problem {
	problems := r.Check(tree)
	return filterProblems(problems)
}

func filterProblems(problems []problem.Problem) []problem.Problem {
	sort.Slice(problems, func(i, j int) bool {
		return problems[i].Severity < problems[j].Severity
	})

	return problems
}
