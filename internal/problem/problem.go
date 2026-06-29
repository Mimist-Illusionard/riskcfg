package problem

import (
	"fmt"

	"github.com/Mimist-Illusionard/riskcfg/internal/cfgtree"
)

type Severity string

const (
	SeverityLow    Severity = "LOW"
	SeverityMedium Severity = "MEDIUM"
	SeverityHigh   Severity = "HIGH"
)

type Problem struct {
	Path           string
	Item           string
	Severity       Severity
	Description    string
	Recommendation string
}

func (p *Problem) String() string {
	return fmt.Sprintf("%s: (%s) %s. %s", p.Severity, p.Path, p.Description, p.Recommendation)
}

func New(node *cfgtree.Node, s Severity, desc, recmd string) *Problem {
	return &Problem{
		Path:           node.Path,
		Item:           node.Key,
		Severity:       s,
		Description:    desc,
		Recommendation: recmd,
	}
}
