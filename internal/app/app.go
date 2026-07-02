package app

import (
	"errors"
	"fmt"

	"github.com/Mimist-Illusionard/riskcfg/internal/cli"
	"github.com/Mimist-Illusionard/riskcfg/internal/config"
	"github.com/Mimist-Illusionard/riskcfg/internal/parser"
)

func Run(cfg *config.Config) error {
	if cfg.Stdin {
		return cli.Run(cfg.Silent)
	}

	tree, err := parser.Parse(cfg.File)
	if err != nil {
		return err
	}

	problems := cli.ScanTree(tree)

	for _, problem := range problems {
		fmt.Println(problem.String())
	}

	if !cfg.Silent && len(problems) > 0 {
		return errors.New("errors found")
	}

	return nil
}
