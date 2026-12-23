package module

import (
	cve_2021_3493 "github.com/ctrsploit/ctrsploit/vul/cve-2021-3493"
	cve_2022_0492 "github.com/ctrsploit/ctrsploit/vul/cve-2022-0492"
	cve_2022_0847 "github.com/ctrsploit/ctrsploit/vul/cve-2022-0847"
	cve_2026_143204 "github.com/ctrsploit/ctrsploit/vul/cve-2026-143204"
	cve_2026_31431 "github.com/ctrsploit/ctrsploit/vul/cve-2026-31431"
	cve_2026_43284 "github.com/ctrsploit/ctrsploit/vul/cve-2026-43284"
	cve_2026_43500 "github.com/ctrsploit/ctrsploit/vul/cve-2026-43500"
	cve_2026_46300 "github.com/ctrsploit/ctrsploit/vul/cve-2026-46300"
	cve_2026_64564 "github.com/ctrsploit/ctrsploit/vul/cve-2026-64564"
	"github.com/urfave/cli/v3"
)

var Kernel = &cli.Command{
	Name:      "kernel",
	Aliases:   []string{"k"},
	Usage:     "kernel related vulnerabilities",
	UsageText: "ctrsploit module kernel [vul-name]",
	Description: `Kernel related vulnerabilities, focused on kernel CVEs
grouped as a logical module entrypoint.`,
	Commands: []*cli.Command{
		cve_2021_3493.VulCmd,
		cve_2022_0492.VulCmd,
		cve_2022_0847.VulCmd,
		cve_2026_31431.VulCmd,
		cve_2026_43284.VulCmd,
		cve_2026_43500.VulCmd,
		cve_2026_46300.VulCmd,
		cve_2026_64564.VulCmd,
		cve_2026_143204.VulCmd,
	},
}
