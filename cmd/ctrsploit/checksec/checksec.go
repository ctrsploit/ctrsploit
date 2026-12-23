package checksec

//goland:noinspection GoSnakeCaseUsage
import (
	"github.com/ctrsploit/ctrsploit/cmd/ctrsploit/env"
	"github.com/ctrsploit/ctrsploit/vul/caps/bpf"
	"github.com/ctrsploit/ctrsploit/vul/caps/shocker"
	"github.com/ctrsploit/ctrsploit/vul/caps/sys_admin"
	"github.com/ctrsploit/ctrsploit/vul/caps/sys_ptrace"
	"github.com/ctrsploit/ctrsploit/vul/caps/sys_ptrace/pid_host"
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
	"github.com/ctrsploit/ctrsploit/vul/naked"
	"github.com/ctrsploit/ctrsploit/vul/namespace/net"
	"github.com/ctrsploit/ctrsploit/vul/namespace/pid"
	nvidia_dma_pagecache_write "github.com/ctrsploit/ctrsploit/vul/nvidia-dma-pagecache-write"
	access_secrets "github.com/ctrsploit/ctrsploit/vul/sa-token/access-secrets"
	sa_token_policy "github.com/ctrsploit/ctrsploit/vul/sa-token/policy"
	docker_sock "github.com/ctrsploit/ctrsploit/vul/shared-socket/docker-sock"
	"github.com/urfave/cli/v3"
)

var Command = &cli.Command{
	Name:    "checksec",
	Aliases: []string{"c"},
	Usage:   "check security inside a container",
	Commands: []*cli.Command{
		Auto,
		env.Command,
		cve_2016_8867.CheckSecCmd,
		cve_2019_5736.CheckSecCmd,
		cve_2020_8558.CheckSecCmd,
		cve_2020_15257.CheckSecCmd,
		cve_2021_25741.CheckSecCmd,
		cve_2021_25748.CheckSecCmd,
		cve_2021_30465.CheckSecCmd,
		cve_2021_3493.CheckSecCmd,
		cve_2022_0492.CheckSecCmd,
		cve_2022_0847.CheckSecCmd,
		cve_2022_39253.CheckSecCmd,
		cve_2024_0132.CheckSecCmd,
		cve_2024_23650.CheckSecCmd,
		cve_2024_40635.CheckSecCmd,
		cve_2025_23266.CheckSecCmd,
		cve_2025_47290.CheckSecCmd,
		cve_2025_62725.CheckSecCmd,
		cve_2026_23111.CheckSecCmd,
		cve_2026_31431.CheckSecCmd,
		cve_2026_43284.CheckSecCmd,
		cve_2026_43500.CheckSecCmd,
		cve_2026_46300.CheckSecCmd,
		cve_2026_64564.CheckSecCmd,
		cve_2026_143204.CheckSecCmd,
		fork_bomb.CheckSecCmd,
		shocker.CheckSecCmd,
		sys_admin.CheckSecCmd,
		bpf.CheckSecCmd,
		sys_ptrace.CheckSecCmd,
		pid_host.CheckSecCmd,
		naked.CheckSecCmd,
		nvidia_dma_pagecache_write.CheckSecCmd,
		net.CheckSecCmd,
		pid.CheckSecCmd,
		access_secrets.CheckSecCmd,
		sa_token_policy.CheckSecCmd,
		docker_sock.CheckSecCmd,
	},
}
