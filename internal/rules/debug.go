package rules

import (
	"fmt"

	"github.com/Mimist-Illusionard/riskcfg/internal/cfgtree"
	"github.com/Mimist-Illusionard/riskcfg/internal/problem"
)

// DebugEnableRule finds all allowed debug values in the configuration file
type DebugEnableRule struct{}

func (r DebugEnableRule) ID() string {
	return "DEBUG_ENABLED"
}

func (r DebugEnableRule) Description() string {
	return "Debug mode enabled"
}

func (r DebugEnableRule) Recommendation() string {
	return "Disable debug mode in production configuration"
}

func (r DebugEnableRule) Check(node *cfgtree.Node) []problem.Problem {
	problems := make([]problem.Problem, 0)

	cfgtree.Walk(node, func(n *cfgtree.Node) {
		if debugKey(n.Key) && n.Value == true || fmt.Sprint(n.Value) == "debug" {
			problems = append(problems, *problem.New(n,
				problem.SeverityLow,
				r.ID(),
				r.Description(),
				r.Recommendation(),
			))
		}
	})

	return problems
}

func debugKey(key string) bool {
	switch key {
	case "debug", "dev_mode", "development", "show_errors", "stacktrace", "level":
		return true
	default:
		return false
	}
}
