package app

import (
	"flag"
	"fmt"

	"github.com/Mimist-Illusionard/riskcfg/internal/parser"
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

	fmt.Println(tree.String())

	return nil
}
