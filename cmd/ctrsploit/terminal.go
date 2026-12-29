package main

import (
	"context"
	"strings"

	"github.com/ctrsploit/sploit-spec/pkg/colorful"
	"github.com/ctrsploit/sploit-spec/pkg/printer"
	"github.com/urfave/cli/v3"
)

// sploit-spec sets white on titles and bright white on descriptions. Use
// the terminal's foreground (SGR 39) while retaining bold and underline.
var terminalForeground = strings.NewReplacer(
	"\x1b[37;", "\x1b[39;",
	"\x1b[97;", "\x1b[39;",
	"\x1b[37m", "\x1b[39m",
	"\x1b[97m", "\x1b[39m",
)

type terminalOutput struct{ colorful.Output }

func (o terminalOutput) Title(text string) string {
	return terminalForeground.Replace(o.Output.Title(text))
}

func useTerminalForeground(cmd *cli.Command) {
	// The global flags select the output and worker in their Before hook.
	before := cmd.Before
	cmd.Before = func(ctx context.Context, cmd *cli.Command) (context.Context, error) {
		if before != nil {
			var err error
			if ctx, err = before(ctx, cmd); err != nil {
				return ctx, err
			}
		}
		// Titles use the global output even when JSON takes precedence
		// for the worker. Result items construct their own colors.
		if _, ok := colorful.O.(colorful.Colorful); ok {
			colorful.O = terminalOutput{colorful.O}
		}
		if printer.Printer.Type == printer.TypeColorful {
			printItem := printer.Printer.PrintFunc
			printer.Printer.PrintFunc = func(item interface{}) string {
				return terminalForeground.Replace(printItem(item))
			}
		}
		return ctx, nil
	}
}
