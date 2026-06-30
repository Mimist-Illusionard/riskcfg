package rules

import (
	"fmt"

	"github.com/Mimist-Illusionard/riskcfg/internal/cfgtree"
	"github.com/Mimist-Illusionard/riskcfg/internal/problem"
)

// WeakAlgorithmRule finds all algorithms that is weak or need not be used
type WeakAlgorithmRule struct{}

func (r WeakAlgorithmRule) ID() string {
	return "WEAK_ALGORITHM"
}

func (r WeakAlgorithmRule) Description() string {
	return "Weak algorithm is used"
}

func (r WeakAlgorithmRule) Recommendation() string {
	return "Use stronger algorithm like AES-256, RSA-4096, or SHA-3"
}

func (r WeakAlgorithmRule) Check(node *cfgtree.Node) []problem.Problem {
	problems := make([]problem.Problem, 0)

	cfgtree.Walk(node, func(n *cfgtree.Node) {
		if algorithmKey(n.Key) && isWeakAlgorithms(fmt.Sprint(n.Value)) {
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

func algorithmKey(key string) bool {
	switch key {
	case "digest-algorithm", "algorithm":
		return true
	default:
		return false
	}
}

func isWeakAlgorithms(value string) bool {
	switch value {
	case "DES", "3DES", "RC4", "MD5", "SHA-1":
		return true
	default:
		return false
	}
}
