package app

import (
	"flag"
	"fmt"

	"github.com/Mimist-Illusionard/riskcfg/internal/parser"
	"github.com/Mimist-Illusionard/riskcfg/internal/rules"
	"github.com/Mimist-Illusionard/riskcfg/internal/scanner"
)

func Run(args []string) error {
	fs := flag.NewFlagSet("riskcfg", flag.ContinueOnError)

	// TODO(Ilya): Don't forget to implement this flags
	//silent := fs.String("silent", "", "no exit on error")
	//stdin := fs.String("stdin", "", "reads configuration from stdin")

	if err := fs.Parse(args); err != nil {
		return err
	}

	path := fs.Arg(0)
	tree, err := parser.Parse(path)
	if err != nil {
		return err
	}

	r := rules.NewRegistry()
	r.RegisterRules(rules.DefaultRegistry())
	p := scanner.Scan(r, tree)

	for _, problem := range p {
		fmt.Println(problem.String())
	}

	return nil
}
