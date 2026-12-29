package docker

import (
	"context"
	"time"

	"github.com/ctrsploit/sploit-spec/pkg/prerequisite"
	"github.com/docker/docker/client"
	"github.com/ssst0n3/awesome_libs/awesome_error"
)

const defaultInfoTimeout = 5 * time.Second

// InfoAccessible checks whether the Docker Info API can be called via docker.sock.
type InfoAccessible struct {
	prerequisite.BasePrerequisite
	SockPath     string
	SockPathFunc func() (string, error)
	Timeout      time.Duration
	clientOpts   []client.Opt
}

func (p *InfoAccessible) Check() (bool, error) {
	return p.CheckTemplate(func() {
		sock := p.SockPath
		if sock == "" && p.SockPathFunc != nil {
			var err error
			sock, err = p.SockPathFunc()
			if err != nil {
				awesome_error.CheckDebug(err)
				return
			}
		}
		if sock == "" && len(p.clientOpts) == 0 {
			return
		}

		timeout := p.Timeout
		if timeout <= 0 {
			timeout = defaultInfoTimeout
		}
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()

		var opts []client.Opt
		if len(p.clientOpts) > 0 {
			opts = p.clientOpts
		} else {
			opts = []client.Opt{
				client.WithHost("unix://" + sock),
				client.WithAPIVersionNegotiation(),
			}
		}

		cli, err := client.NewClientWithOpts(opts...)
		if err != nil {
			awesome_error.CheckDebug(err)
			return
		}
		defer cli.Close()

		if _, err = cli.Info(ctx); err != nil {
			awesome_error.CheckDebug(err)
			return
		}
		p.Satisfied = true
	})
}
