package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/urfave/cli/v3"
)

const usage = "A command-line toolkit for container security testing"
const languageUsage = "Help language (en or zh)"

// Only localize the CLI's shared help text. Module names, flags, results
// and machine-readable output keep their original spelling.
var chineseHelp = strings.NewReplacer(
	"NAME:", "名称",
	"USAGE:", "用法",
	"VERSION:", "版本",
	"DESCRIPTION:", "说明",
	"CATEGORY:", "类别",
	"COMMANDS:", "命令",
	"GLOBAL OPTIONS:", "全局选项",
	"OPTIONS:", "选项",
	"[global options]", "[全局选项]",
	"[command [command options]]", "[命令 [命令选项]]",
	"[options]", "[选项]",
	"[arguments...]", "[参数...]",
	usage, "容器安全测试命令行工具",
	languageUsage, "帮助语言（en 或 zh）",
	"--language string", "--language <语言>",
	"Shows a list of commands or help for one command", "列出命令或显示指定命令的帮助",
	"Show the sploit version information", "显示工具版本信息",
	"show which version of spec the sploit tool follows", "显示工具遵循的规范版本",
	"Output information for helping debugging sploit", "输出调试信息",
	"enable experimental feature", "启用实验性功能",
	"output colorfully", "使用彩色输出",
	"output in json format", "以 JSON 格式输出",
	"show help", "显示帮助",
	"(default: ", "(默认值 ",
)

func installHelpLanguage(root *cli.Command) func() {
	root.Flags = append(root.Flags, &cli.StringFlag{
		Name:  "language",
		Value: "en",
		Usage: languageUsage,
		Validator: func(value string) error {
			if value != "en" && value != "zh" {
				return fmt.Errorf("unsupported help language %q (expected en or zh)", value)
			}
			return nil
		},
	})

	// urfave/cli handles --help before Before and flag actions run.
	// Read the parsed flag at render time and scope the hook to this app.
	previous := cli.HelpPrinter
	cli.HelpPrinter = func(w io.Writer, tmpl string, data any) {
		cmd, ok := data.(*cli.Command)
		if !ok || cmd.Root() != root || root.String("language") != "zh" {
			previous(w, tmpl, data)
			return
		}
		var buf strings.Builder
		previous(&buf, tmpl, data)
		_, _ = chineseHelp.WriteString(w, buf.String())
	}
	return func() { cli.HelpPrinter = previous }
}
