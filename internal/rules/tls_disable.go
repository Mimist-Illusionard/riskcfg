package rules

import (
	"fmt"

	"github.com/Mimist-Illusionard/riskcfg/internal/cfgtree"
	"github.com/Mimist-Illusionard/riskcfg/internal/problem"
)

// TLSDisableRule finds all disables of tls in the configuration file
type TLSDisableRule struct{}

func (r TLSDisableRule) ID() string {
	return "TLS_DISABLE"
}

func (r TLSDisableRule) Description() string {
	return "TLS is disabled by default"
}

func (r TLSDisableRule) Recommendation() string {
	return "Enable TLS"
}

func (r TLSDisableRule) Check(node *cfgtree.Node) []problem.Problem {
	problems := make([]problem.Problem, 0)

	cfgtree.Walk(node, func(n *cfgtree.Node) {
		if tlsKey(n.Key) && (fmt.Sprint(n.Value) == "disable" || fmt.Sprint(n.Value) == "false") {
			problems = append(problems, *problem.New(n,
				problem.SeverityHigh,
				r.ID(),
				r.Description(),
				r.Recommendation(),
			))
		}
	})

	return problems
}

func tlsKey(key string) bool {
	switch key {
	case "tls", "sslmode":
		return true
	default:
		return false
	}
}
