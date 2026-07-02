package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/Mimist-Illusionard/riskcfg/internal/cli"
	"github.com/Mimist-Illusionard/riskcfg/internal/config"
	"github.com/Mimist-Illusionard/riskcfg/internal/parser"
	"github.com/Mimist-Illusionard/riskcfg/internal/rules"
	"github.com/Mimist-Illusionard/riskcfg/internal/transport/grpc"
	"github.com/Mimist-Illusionard/riskcfg/internal/transport/http"
)

var ErrCfg = errors.New("file path is required")

func Run(cfg *config.Config) error {
	r := rules.NewRegistry(nil)

	if cfg.Stdin {
		return cli.Run(r, cfg.Silent)
	}
	if cfg.HttpPort != "" {
		return http.Serve(r, cfg.HttpPort)
	}
	if cfg.GrpcPort != "" {
		return grpc.Serve(r, cfg.GrpcPort)
	}

	if cfg.File == "" {
		return ErrCfg
	}

	ctx := context.Background()

	tree, err := parser.Parse(ctx, cfg.File)
	if err != nil {
		return err
	}

	problems := r.Scan(ctx, tree)

	for _, problem := range problems {
		fmt.Println(problem.String())
	}

	if !cfg.Silent && len(problems) > 0 {
		return errors.New("errors found")
	}

	return nil
}
