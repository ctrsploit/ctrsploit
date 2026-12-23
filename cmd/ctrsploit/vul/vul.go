package vul

//goland:noinspection GoSnakeCaseUsage
import (
	"github.com/ctrsploit/ctrsploit/vul/caps"
	cve_2016_8867 "github.com/ctrsploit/ctrsploit/vul/cve-2016-8867"
	cve_2019_5736 "github.com/ctrsploit/ctrsploit/vul/cve-2019-5736"
	cve_2020_15257 "github.com/ctrsploit/ctrsploit/vul/cve-2020-15257"
	cve_2020_8558 "github.com/ctrsploit/ctrsploit/vul/cve-2020-8558"
	cve_2021_25741 "github.com/ctrsploit/ctrsploit/vul/cve-2021-25741"
	cve_2021_25748 "github.com/ctrsploit/ctrsploit/vul/cve-2021-25748"
	cve_2021_30465 "github.com/ctrsploit/ctrsploit/vul/cve-2021-30465"
	cve_2021_3493 "github.com/ctrsploit/ctrsploit/vul/cve-2021-3493"
	cve_2022_0492 "github.com/ctrsploit/ctrsploit/vul/cve-2022-0492"
	cve_2022_0847 "github.com/ctrsploit/ctrsploit/vul/cve-2022-0847"
	cve_2022_39253 "github.com/ctrsploit/ctrsploit/vul/cve-2022-39253"
	cve_2024_0132 "github.com/ctrsploit/ctrsploit/vul/cve-2024-0132"
	cve_2024_23650 "github.com/ctrsploit/ctrsploit/vul/cve-2024-23650"
	cve_2024_40635 "github.com/ctrsploit/ctrsploit/vul/cve-2024-40635"
	cve_2025_23266 "github.com/ctrsploit/ctrsploit/vul/cve-2025-23266"
	cve_2025_47290 "github.com/ctrsploit/ctrsploit/vul/cve-2025-47290"
	cve_2025_62725 "github.com/ctrsploit/ctrsploit/vul/cve-2025-62725"
	cve_2026_143204 "github.com/ctrsploit/ctrsploit/vul/cve-2026-143204"
	cve_2026_23111 "github.com/ctrsploit/ctrsploit/vul/cve-2026-23111"
	cve_2026_31431 "github.com/ctrsploit/ctrsploit/vul/cve-2026-31431"
	cve_2026_43284 "github.com/ctrsploit/ctrsploit/vul/cve-2026-43284"
	cve_2026_43500 "github.com/ctrsploit/ctrsploit/vul/cve-2026-43500"
	cve_2026_46300 "github.com/ctrsploit/ctrsploit/vul/cve-2026-46300"
	cve_2026_64564 "github.com/ctrsploit/ctrsploit/vul/cve-2026-64564"
	fork_bomb "github.com/ctrsploit/ctrsploit/vul/fork-bomb"
	"github.com/ctrsploit/ctrsploit/vul/kubeconfig"
	"github.com/ctrsploit/ctrsploit/vul/naked"
	"github.com/ctrsploit/ctrsploit/vul/namespace"
	nvidia_dma_pagecache_write "github.com/ctrsploit/ctrsploit/vul/nvidia-dma-pagecache-write"
	sa_token "github.com/ctrsploit/ctrsploit/vul/sa-token"
	shared_socket "github.com/ctrsploit/ctrsploit/vul/shared-socket"
	"github.com/urfave/cli/v3"
)

var Command = &cli.Command{
	Name:    "vul",
	Aliases: []string{"v"},
	Usage:   "list vulnerabilities",
	Commands: []*cli.Command{
		cve_2016_8867.VulCmd,
		cve_2019_5736.VulCmd,
		cve_2020_8558.VulCmd,
		cve_2020_15257.VulCmd,
		cve_2021_25741.VulCmd,
		cve_2021_25748.VulCmd,
		cve_2021_30465.VulCmd,
		cve_2021_3493.VulCmd,
		cve_2022_0492.VulCmd,
		cve_2022_0847.VulCmd,
		cve_2022_39253.VulCmd,
		cve_2024_0132.VulCmd,
		cve_2024_23650.VulCmd,
		cve_2024_40635.VulCmd,
		cve_2025_23266.VulCmd,
		cve_2025_47290.VulCmd,
		cve_2025_62725.VulCmd,
		cve_2026_23111.VulCmd,
		cve_2026_31431.VulCmd,
		cve_2026_43284.VulCmd,
		cve_2026_43500.VulCmd,
		cve_2026_46300.VulCmd,
		cve_2026_64564.VulCmd,
		cve_2026_143204.VulCmd,
		fork_bomb.VulCmd,
		kubeconfig.VulCmd,
		naked.VulCmd,
		nvidia_dma_pagecache_write.VulCmd,
		caps.VulCmd,
		namespace.VulCmd,
		sa_token.VulCmd,
		shared_socket.VulCmd,
	},
}
