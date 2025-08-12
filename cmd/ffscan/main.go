package main

import (
	"context"
	"fmt"
	"os"

	"github.com/Galdoba/ffscan/internal/appcontext"
	"github.com/Galdoba/ffscan/internal/command"
	"github.com/Galdoba/ffscan/internal/declare"
	"github.com/urfave/cli/v3"
)

func main() {
	appName := declare.APP_NAME
	actx := initAppContext()
	if actx.ErrInit != nil {
		fmt.Fprintf(os.Stderr, "init error: %v", actx.ErrInit)
		os.Exit(1)
	}

	cmd := cli.Command{
		Name:           appName,
		Aliases:        []string{},
		Usage:          "",
		UsageText:      "fast scan media files and return requested info as astring",
		ArgsUsage:      "",
		Version:        declare.APP_VERSION,
		Description:    "",
		DefaultCommand: "",
		Category:       "",
		Commands: []*cli.Command{
			command.ListLanguages(actx),
		},
		Flags:   []cli.Flag{},
		Authors: []any{"galdoba"},
		ExitErrHandler: func(context.Context, *cli.Command, error) {
		},
		Metadata: map[string]interface{}{
			"actx": actx,
		},
	}
	if err := cmd.Run(context.Background(), os.Args); err != nil {
		fmt.Fprintf(os.Stderr, "shutdown with error: %v", err)
		os.Exit(1)
	}
	os.Exit(0)
}

func initAppContext() *appcontext.AppContext {
	return appcontext.InitAppContext()
}
