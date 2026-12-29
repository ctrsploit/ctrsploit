package main

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/urfave/cli/v3"
)

func TestHelpLanguage(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want []string
	}{
		{[]string{"--help"}, []string{"USAGE:", "GLOBAL OPTIONS:", "--language", "Help language"}},
		{[]string{"--language=en", "-h"}, []string{"USAGE:", "show help"}},
		{[]string{"--language", "zh", "--help"}, []string{"容器安全", "用法", "全局选项", "显示帮助", "--language <语言>", "帮助语言"}},
		{[]string{"--language=zh", "help"}, []string{"命令", "列出命令"}},
		{[]string{"--language=zh", "help", "sample"}, []string{"用法", "sample", "Sample output"}},
		{[]string{"--language", "zh", "sample", "-h"}, []string{"用法", "sample", "Sample output"}},
		{[]string{"--language=zh", "sample"}, []string{`{"message":"show help"}`}},
	} {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			var buf bytes.Buffer
			root := &cli.Command{
				Name: "test", Usage: usage, Writer: &buf,
				Commands: []*cli.Command{{
					Name: "sample", Usage: "Sample output",
					Action: func(context.Context, *cli.Command) error {
						_, err := fmt.Fprint(&buf, `{"message":"show help"}`)
						return err
					},
				}},
			}
			restore := installHelpLanguage(root)
			defer restore()
			if err := root.Run(context.Background(), append([]string{"test"}, tc.args...)); err != nil {
				t.Fatal(err)
			}
			for _, text := range tc.want {
				if !strings.Contains(buf.String(), text) {
					t.Errorf("missing %q in %q", text, buf.String())
				}
			}
		})
	}
}

func TestInvalidHelpLanguage(t *testing.T) {
	var buf bytes.Buffer
	root := &cli.Command{Name: "test", Writer: &buf, ErrWriter: &buf}
	restore := installHelpLanguage(root)
	defer restore()
	err := root.Run(context.Background(), []string{"test", "--language=unknown", "--help"})
	if err == nil || !strings.Contains(err.Error(), "expected en or zh") {
		t.Fatalf("unexpected error %v", err)
	}
}
