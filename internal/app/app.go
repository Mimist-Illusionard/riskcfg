package app

import (
	"errors"
	"flag"
	"fmt"

	"github.com/Mimist-Illusionard/riskcfg/internal/parser"
	"github.com/Mimist-Illusionard/riskcfg/internal/scanner"
)

func Run(args []string) error {
	fs := flag.NewFlagSet("riskcfg", flag.ContinueOnError)

	var silent bool
	var readStdin bool

	fs.BoolVar(&silent, "s", false, "no exit on error")
	fs.BoolVar(&silent, "silent", false, "no exit on error")
	fs.BoolVar(&readStdin, "stdin", false, "read configuration from stdin")

	if err := fs.Parse(args); err != nil {
		return err
	}

	if readStdin {
		return scanner.RunStdin(silent)
	}

	if fs.NArg() == 0 {
		return errors.New("config file path is required")
	}

	path := fs.Arg(0)

	tree, err := parser.Parse(path)
	if err != nil {
		return err
	}

	problems := scanner.ScanTree(tree)

	for _, problem := range problems {
		fmt.Println(problem.String())
	}

	if !silent && len(problems) > 0 {
		return errors.New("errors found")
	}

	return nil
}
