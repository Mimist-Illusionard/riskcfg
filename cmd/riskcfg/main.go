package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/Mimist-Illusionard/riskcfg/internal/app"
	"github.com/Mimist-Illusionard/riskcfg/internal/config"
)

var silent bool
var readStdin bool

var httpPort string

var ErrCfg = errors.New("config file path is required")
var ErrFile = errors.New("need file path or use -s, -http flags")

func main() {
	fs := flag.NewFlagSet("riskcfg", flag.ContinueOnError)

	fs.BoolVar(&silent, "s", false, "no exit on error")
	fs.BoolVar(&silent, "silent", false, "no exit on error")
	fs.BoolVar(&readStdin, "stdin", false, "read configuration from stdin")

	fs.StringVar(&httpPort, "http", "8080", "starts riskcfg with http")

	if fs.NArg() == 0 && httpPort == "" {
		fmt.Fprintln(os.Stderr, ErrCfg)
		return
	}

	if err := fs.Parse(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, ErrFile)
		return
	}

	cfg := config.New(silent, readStdin, fs.Arg(0), httpPort)
	if err := app.Run(cfg); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
