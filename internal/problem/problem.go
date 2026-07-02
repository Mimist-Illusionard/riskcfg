package problem

import (
	"fmt"

	"github.com/Mimist-Illusionard/riskcfg/internal/tree"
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
func New(node *tree.Node, s Severity, id, desc, recmd string) *Problem {
	return &Problem{
		ID:             id,
		Path:           node.Path,
		Item:           node.Key,
		Severity:       s,
		Description:    desc,
		Recommendation: recmd,
	}
}

func ConvertToArray(problems []Problem) []string {
	res := make([]string, 0)
	for _, p := range problems {
		res = append(res, p.String())
	}

	return res
}
