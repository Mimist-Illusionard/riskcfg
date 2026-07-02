package cli

import (
	"sort"

	"github.com/Mimist-Illusionard/riskcfg/internal/problem"
	"github.com/Mimist-Illusionard/riskcfg/internal/rules"
	"github.com/Mimist-Illusionard/riskcfg/internal/tree"
)

// Scan tree.Node and filter founded problems by problem.Severity (HIGH, MEDIUM, LOW)
func Scan(r *rules.Registry, tree *tree.Node) []problem.Problem {
	problems := r.Check(tree)
	return filterProblems(problems)
}

func filterProblems(problems []problem.Problem) []problem.Problem {
	sort.Slice(problems, func(i, j int) bool {
		return problems[i].Severity < problems[j].Severity
	})

	return problems
}
