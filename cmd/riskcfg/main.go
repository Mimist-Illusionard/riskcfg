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

var ErrCfg = errors.New("config file path is required")
var ErrFile = errors.New("need file path or use -s, -http flags")

func main() {
	fs := flag.NewFlagSet("riskcfg", flag.ContinueOnError)

	fs.BoolVar(&silent, "s", false, "no exit on error")
	fs.BoolVar(&silent, "silent", false, "no exit on error")
	fs.BoolVar(&readStdin, "stdin", false, "read configuration from stdin")

	fs.StringVar(&httpPort, "http", "", "starts as http server")
	fs.StringVar(&gRPCPort, "grpc", "", "starts as gRPC server")

	if err := fs.Parse(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, ErrFile)
		return
	}

	//TODO(Ilya): Change this to more elegant way
	if fs.NArg() == 0 && httpPort == "" && gRPCPort == "" && readStdin == false {
		fmt.Fprintln(os.Stderr, ErrCfg)
		return
	}

	cfg := config.New(silent, readStdin, httpPort, gRPCPort, fs.Arg(0))
	if err := app.Run(cfg); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
