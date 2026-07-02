package rules

import (
	"context"
	"slices"
	"sort"

	"github.com/Mimist-Illusionard/riskcfg/internal/problem"
	"github.com/Mimist-Illusionard/riskcfg/internal/tree"
)

// Registry contains all registered rules
// and allow to Check input tree.Node by rules
type Registry struct {
	rules []Rule
}

// NewRegistry creates Registry to manage rules
func NewRegistry(r []Rule) *Registry {
	if len(r) == 0 {
		return &Registry{rules: DefaultRegistry()}
	}

	return &Registry{rules: r}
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
func (r *Registry) Check(ctx context.Context, n *tree.Node) []problem.Problem {
	problems := make([]problem.Problem, 0)
	for _, rule := range r.rules {
		if err := ctx.Err(); err != nil {
			return nil
		}

		p := rule.Check(n)
		for _, prob := range p {
			problems = append(problems, prob)
		}
	}

	return problems
}

// Scan tree.Node and filter founded problems by problem.Severity (HIGH, MEDIUM, LOW)
func (r *Registry) Scan(ctx context.Context, tree *tree.Node) []problem.Problem {
	problems := r.Check(ctx, tree)
	return filterProblems(ctx, problems)
}

func filterProblems(ctx context.Context, problems []problem.Problem) []problem.Problem {
	if err := ctx.Err(); err != nil {
		return nil
	}

	sort.Slice(problems, func(i, j int) bool {
		return problems[i].Severity < problems[j].Severity
	})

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
