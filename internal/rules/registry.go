package rules

import (
	"slices"

	"github.com/Mimist-Illusionard/riskcfg/internal/cfgtree"
	"github.com/Mimist-Illusionard/riskcfg/internal/problem"
)

// Registry contains all registered rules
// and allow to Check input cfgtree.Node by rules
type Registry struct {
	rules []Rule
}

// NewRegistry creates Registry to manage rules
func NewRegistry() *Registry {
	return &Registry{rules: make([]Rule, 0)}
}

// RegisterRules allows to register multiple rules
func (r *Registry) RegisterRules(rules []Rule) *Registry {
	for _, rule := range rules {
		r.Register(rule)
	}

	return r
}

// Register rule to the registry rules pool
func (r *Registry) Register(rule Rule) {
	if ok := slices.Contains(r.rules, rule); ok {
		return
	}

	r.rules = append(r.rules, rule)
}

// Check iterates over all registered rules and return list of problems
func (r *Registry) Check(n *cfgtree.Node) []problem.Problem {
	problems := make([]problem.Problem, 0)
	for _, rule := range r.rules {
		probs := rule.Check(n)
		for _, prob := range probs {
			problems = append(problems, prob)
		}
	}

	return problems
}

// DefaultRegistry contains set of default rules for further checking
func DefaultRegistry() []Rule {
	return []Rule{
		DebugEnableRule{},
		PasswordOpenRule{},
		TLSDisableRule{},
		WeakAlgorithmRule{},
	}
}
