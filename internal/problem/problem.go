package problem

import (
	"fmt"

	"github.com/Mimist-Illusionard/riskcfg/internal/cfgtree"
)

type Severity string

const (
	SeverityHigh   Severity = "HIGH"
	SeverityMedium Severity = "MEDIUM"
	SeverityLow    Severity = "LOW"
)

type Problem struct {
	ID             string
	Path           string
	Item           string
	Severity       Severity
	Description    string
	Recommendation string
}

func (p *Problem) String() string {
	return fmt.Sprintf("%s: (%s) %s. %s. [%s]", p.Severity, p.Path, p.Description, p.Recommendation, p.ID)
}

// New returns problem with passed params
func New(node *cfgtree.Node, s Severity, id, desc, recmd string) *Problem {
	return &Problem{
		ID:             id,
		Path:           node.Path,
		Item:           node.Key,
		Severity:       s,
		Description:    desc,
		Recommendation: recmd,
	}
}
