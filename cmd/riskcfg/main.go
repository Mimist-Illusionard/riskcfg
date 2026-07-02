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
var gRPCPort string

var ErrFile = errors.New("file path is required or use --silent, --http, --grpc flags")

func main() {
	fs := flag.NewFlagSet("riskcfg", flag.ContinueOnError)

	fs.BoolVar(&silent, "s", false, "no exit on error")
	fs.BoolVar(&silent, "silent", false, "no exit on error")
	fs.BoolVar(&readStdin, "stdin", false, "read configuration from stdin")

	fs.StringVar(&httpPort, "http", "", "starts as http server (need port)")
	fs.StringVar(&gRPCPort, "grpc", "", "starts as gRPC server (need port)")

	if err := fs.Parse(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, ErrFile)
		return
	}

	cfg := config.New(silent, readStdin, httpPort, gRPCPort, fs.Arg(0))
	if err := app.Run(cfg); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
