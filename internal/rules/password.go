package rules

import (
	"fmt"
	"strings"

	"github.com/Mimist-Illusionard/riskcfg/internal/cfgtree"
	"github.com/Mimist-Illusionard/riskcfg/internal/problem"
)

// PasswordOpenRule finds all unshielded password values in the configuration file
type PasswordOpenRule struct{}

func (r PasswordOpenRule) ID() string {
	return "OPEN_PASSWORD"
}

func (r PasswordOpenRule) Description() string {
	return "Password is open and can be seen by everyone"
}

func (r PasswordOpenRule) Recommendation() string {
	return "Use methods of shielding or export keys into Vaults"
}

func (r PasswordOpenRule) Check(node *cfgtree.Node) []problem.Problem {
	problems := make([]problem.Problem, 0)

	cfgtree.Walk(node, func(n *cfgtree.Node) {

		if passwordKey(n.Key) && !strings.Contains(fmt.Sprint(n.Value), "${") {
			problems = append(problems, *problem.New(n,
				problem.SeverityMedium,
				r.ID(),
				r.Description(),
				r.Recommendation(),
			))
		}
	})

	return problems
}

func passwordKey(key string) bool {
	switch key {
	case "password", "pass", "paswrd", "PASSWORD", "PASS":
		return true
	default:
		return false
	}
}
