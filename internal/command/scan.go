package command

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/Galdoba/ffscan/internal/appcontext"
	"github.com/Galdoba/ffscan/internal/flags"
	"github.com/Galdoba/ffscan/internal/scanner"
	"github.com/urfave/cli/v3"
)

// Before: func(context.Context, *cli.Command) (context.Context, error) {
// },
// func ListLanguages(actx appcontext.AppContext) *cli.Command {
// 	return func(ctx context.Context, c *cli.Command) error {
// 		args := c.Args().Slice()
// 		scans := scanner.Scan(actx, args...)
// 		langs := make(map[int][]string)
// 		for _, data := range scans {
// 			if data.ScanError != nil || !c.Bool(flags.IGNORE_ERRORS) {
// 				return fmt.Errorf("scan error: %v", data.ScanError)
// 			}
// 			langs[len(langs)] = data.Languages
// 		}
// 		for i := 0; i < len(langs); i++ {
// 			fmt.Fprintf(os.Stdout, "%v", strings.Join(langs[i], " "))
// 		}
// 		return nil

// 	}
// }

func ListLanguages(actx *appcontext.AppContext) *cli.Command {
	cmd := cli.Command{
		Name:      "languages",
		Usage:     "Show audio stream languages",
		UsageText: "return list of languages from audio stream metadata",
		Action: func(ctx context.Context, c *cli.Command) error {
			args := c.Args().Slice()
			scans := scanner.Scan(actx, args...)
			langs := make(map[int][]string)
			for _, data := range scans {
				if data.ScanError != nil && !c.Bool(flags.IGNORE_ERRORS) {
					return fmt.Errorf("scan error: %v", data.ScanError)
				}
				langs[len(langs)] = data.Languages
			}
			for i := 0; i < len(langs); i++ {
				fmt.Fprintf(os.Stdout, "%v", strings.Join(langs[i], " "))
			}
			return nil
		},
	}
	return &cmd
}
