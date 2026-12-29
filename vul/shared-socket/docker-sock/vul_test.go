package docker_sock

import (
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/ctrsploit/ctrsploit/prerequisite/docker"
	"github.com/ctrsploit/sploit-spec/pkg/prerequisite"
	"github.com/ctrsploit/sploit-spec/pkg/vul"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockMountPointPre struct {
	prerequisite.BasePrerequisite
	mountPoint string
}

func (m *mockMountPointPre) RealMountPoint() string {
	return m.mountPoint
}

func (m *mockMountPointPre) Check() (bool, error) {
	return m.CheckTemplate(func() {
		m.Satisfied = m.mountPoint != ""
	})
}

type mockBoolPre struct {
	prerequisite.BasePrerequisite
	result bool
}

func (m *mockBoolPre) Check() (bool, error) {
	return m.CheckTemplate(func() {
		m.Satisfied = m.result
	})
}

func newMockUnixDockerServer(t *testing.T, status int, body string) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "ds")
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	sockPath := filepath.Join(dir, "d.sock")
	ln, err := net.Listen("unix", sockPath)
	require.NoError(t, err)
	srv := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch {
			case strings.HasSuffix(r.URL.Path, "/_ping"):
				w.Header().Set("Api-Version", "1.45")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte("OK"))
			case strings.HasSuffix(r.URL.Path, "/info"):
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(status)
				_, _ = w.Write([]byte(body))
			default:
				http.NotFound(w, r)
			}
		}),
	}
	go func() { _ = srv.Serve(ln) }()
	t.Cleanup(func() {
		_ = srv.Close()
		_ = ln.Close()
	})
	return sockPath
}

func TestVulnerability_DetectSockPath(t *testing.T) {
	v := vulnerability{
		BaseVulnerability: vul.BaseVulnerability{
			CheckSecPrerequisites: prerequisite.Or(
				&mockMountPointPre{mountPoint: ""},
				&mockMountPointPre{mountPoint: "/var/run/docker.sock"},
			),
		},
	}

	sock, err := v.detectSockPath()
	require.NoError(t, err)
	assert.Equal(t, "/var/run/docker.sock", sock)
}

func TestVulnerability_Exploitable(t *testing.T) {
	t.Run("checksec satisfied and exploitable prerequisite satisfied", func(t *testing.T) {
		v := vulnerability{
			BaseVulnerability: vul.BaseVulnerability{
				Name: "docker.sock",
				CheckSecPrerequisites: prerequisite.Or(
					&mockMountPointPre{mountPoint: "/var/run/docker.sock"},
				),
				ExploitablePrerequisites: &mockBoolPre{
					BasePrerequisite: prerequisite.BasePrerequisite{Name: "docker.sock permission"},
					result:           true,
				},
			},
		}

		exists, err := v.CheckSec(nil)
		require.NoError(t, err)
		assert.True(t, exists)

		exploitable, err := v.Exploitable()
		require.NoError(t, err)
		assert.True(t, exploitable)
	})

	t.Run("checksec satisfied and exploitable prerequisite denied", func(t *testing.T) {
		v := vulnerability{
			BaseVulnerability: vul.BaseVulnerability{
				Name: "docker.sock",
				CheckSecPrerequisites: prerequisite.Or(
					&mockMountPointPre{mountPoint: "/var/run/docker.sock"},
				),
				ExploitablePrerequisites: &mockBoolPre{
					BasePrerequisite: prerequisite.BasePrerequisite{Name: "docker.sock permission"},
					result:           false,
				},
			},
		}

		exists, err := v.CheckSec(nil)
		require.NoError(t, err)
		assert.True(t, exists)

		exploitable, err := v.Exploitable()
		require.NoError(t, err)
		assert.False(t, exploitable)
	})

	t.Run("checksec not satisfied", func(t *testing.T) {
		v := vulnerability{
			BaseVulnerability: vul.BaseVulnerability{
				Name: "docker.sock",
				CheckSecPrerequisites: prerequisite.Or(
					&mockMountPointPre{mountPoint: ""},
				),
				ExploitablePrerequisites: &mockBoolPre{
					BasePrerequisite: prerequisite.BasePrerequisite{Name: "docker.sock permission"},
					result:           true,
				},
			},
		}

		exists, err := v.CheckSec(nil)
		require.NoError(t, err)
		assert.False(t, exists)

		exploitable, err := v.Exploitable()
		require.NoError(t, err)
		assert.False(t, exploitable)
	})

	t.Run("unix socket integration", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("docker client unix:// transport is not supported on Windows")
		}
		for _, tc := range []struct {
			name   string
			status int
			body   string
			want   bool
		}{
			{name: "info 200", status: http.StatusOK, body: `{}`, want: true},
			{name: "info 403", status: http.StatusForbidden, body: `{"message":"permission denied"}`, want: false},
		} {
			t.Run(tc.name, func(t *testing.T) {
				sock := newMockUnixDockerServer(t, tc.status, tc.body)
				v := vulnerability{
					BaseVulnerability: vul.BaseVulnerability{
						Name: "docker.sock",
						CheckSecPrerequisites: prerequisite.Or(
							&mockMountPointPre{mountPoint: sock},
						),
						ExploitablePrerequisites: &docker.InfoAccessible{
							BasePrerequisite: prerequisite.BasePrerequisite{
								Name: "docker.sock permission",
								Info: "can call Docker Info API via docker.sock",
							},
							SockPath: sock,
						},
					},
				}

				exists, err := v.CheckSec(nil)
				require.NoError(t, err)
				assert.True(t, exists)

				exploitable, err := v.Exploitable()
				require.NoError(t, err)
				assert.Equal(t, tc.want, exploitable)
			})
		}
	})
}
