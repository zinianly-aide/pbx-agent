package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/zinianly-aide/pbx-agent/internal/app"
	"github.com/zinianly-aide/pbx-agent/internal/config"
	svc "github.com/zinianly-aide/pbx-agent/internal/service"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stderr))
}

func run(args []string, stderr io.Writer) int {
	var cfgPath string
	fs := flag.NewFlagSet("pbx-agent", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&cfgPath, "config", "configs/config.yaml", "config file")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		return fatalCode(err, stderr)
	}

	cmdArgs := fs.Args()
	if len(cmdArgs) > 0 {
		switch cmdArgs[0] {
		case "install", "start", "stop", "uninstall", "restart":
			return fatalCode(svc.Control(cfg, cmdArgs[0]), stderr)
		case "service":
			return fatalCode(svc.Control(cfg, ""), stderr)
		default:
			fmt.Fprintf(stderr, "unknown command %s\n", cmdArgs[0])
			return 2
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return fatalCode(app.New(cfg).Run(ctx), stderr)
}

func fatalCode(err error, stderr io.Writer) int {
	if err != nil && err != context.Canceled {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}
