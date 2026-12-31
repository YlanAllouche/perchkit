// Command perchkit deploys small sites and serverless applications.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"time"

	"github.com/YlanAllouche/perchkit/internal/cli"
	"github.com/YlanAllouche/perchkit/internal/dashboard"
)

var version = "dev"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "perchkit:", err)
		os.Exit(1)
	}
}
func run() error {
	if len(os.Args) == 2 && (os.Args[1] == "--version" || os.Args[1] == "version") {
		fmt.Println("perchkit", version)
		return nil
	}
	if len(os.Args) == 2 && os.Args[1] == "dashboard" {
		return dashboard.Run()
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()
	return cli.Run(ctx, os.Args[1:], os.Stdout)
}
