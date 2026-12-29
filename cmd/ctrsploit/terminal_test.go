package main

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/ctrsploit/sploit-spec/pkg/colorful"
	"github.com/ctrsploit/sploit-spec/pkg/printer"
	"github.com/ctrsploit/sploit-spec/pkg/result/item"
	"github.com/urfave/cli/v3"
)

func TestTerminalForeground(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	originalOutput, originalWorker := colorful.O, printer.Printer
	t.Cleanup(func() { colorful.O, printer.Printer = originalOutput, originalWorker })

	row := item.Short{Name: "sample", Result: "ok", Description: "details"}
	for _, mode := range []int{printer.TypeText, printer.TypeJson, printer.TypeColorful} {
		worker := printer.NewWorker(mode)
		want := worker.Print(row)
		cmd := &cli.Command{Before: func(ctx context.Context, cmd *cli.Command) (context.Context, error) {
			printer.Printer = worker
			colorful.O = colorful.Text{}
			if mode != printer.TypeText {
				// JSON can be selected together with colorful titles.
				colorful.O = colorful.Colorful{}
			}
			return ctx, nil
		}}
		useTerminalForeground(cmd)
		if _, err := cmd.Before(context.Background(), cmd); err != nil {
			t.Fatal(err)
		}
		if mode == printer.TypeColorful {
			want = strings.ReplaceAll(want, "\x1b[97m", "\x1b[39m")
			if !strings.Contains(want, "\x1b[39m") {
				t.Fatal("missing description color in fixture")
			}
		}
		if mode != printer.TypeText {
			// The title formatter may have cached NO_COLOR at package init.
			raw := colorful.Colorful{}.Title("Heading")
			expected := strings.ReplaceAll(raw, "\x1b[37;", "\x1b[39;")
			if title := colorful.Title("Heading"); title != expected {
				t.Errorf("got title %q, want %q", title, expected)
			}
		}
		if got := printer.Printer.Print(row); got != want {
			t.Errorf("mode %d: got %q, want %q", mode, got, want)
		}
	}
}

func TestTerminalForegroundPreservesOtherStyles(t *testing.T) {
	input := "\x1b[37;4;1mheading\x1b[0m \x1b[97mdetails\x1b[0m \x1b[31merror\x1b[0m"
	want := "\x1b[39;4;1mheading\x1b[0m \x1b[39mdetails\x1b[0m \x1b[31merror\x1b[0m"
	if got := terminalForeground.Replace(input); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestTerminalForegroundReturnsPreviousError(t *testing.T) {
	want := errors.New("setup failed")
	cmd := &cli.Command{Before: func(ctx context.Context, cmd *cli.Command) (context.Context, error) {
		return ctx, want
	}}
	useTerminalForeground(cmd)
	if _, err := cmd.Before(context.Background(), cmd); err != want {
		t.Fatalf("got %v, want %v", err, want)
	}
}
