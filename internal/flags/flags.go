package flags

import "github.com/urfave/cli/v3"

const (
	IGNORE_ERRORS = "ignore-errors"
)

var OnErrExit = &cli.BoolFlag{
	Name: IGNORE_ERRORS,
	// Category:    "",
	// DefaultText: "",
	// HideDefault: false,
	// Usage:       "",
	// Sources:     cli.ValueSourceChain{},
	// Required:    false,
	// Hidden:      false,
	// Local:       false,
	Value: false,
	// Destination: new(bool),
	Aliases: []string{"ie"},
	// TakesFile:   false,
	// Action: func( context.Context,  *cli.Command,  bool) error {
	// },
	// Config:   cli.BoolConfig{},
	// OnlyOnce: false,
	// Validator: func( bool) error {
	// },
	// ValidateDefaults: false,
}
