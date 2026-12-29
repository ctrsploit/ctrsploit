package docker

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/docker/docker/client"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newMockDockerServer(t *testing.T, infoHandler http.HandlerFunc) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/_ping"):
			w.Header().Set("Api-Version", "1.45")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("OK"))
		case strings.HasSuffix(r.URL.Path, "/info"):
			infoHandler(w, r)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestInfoAccessible_Check(t *testing.T) {
	t.Run("info api returns 200 ok and caches result", func(t *testing.T) {
		calls := 0
		srv := newMockDockerServer(t, func(w http.ResponseWriter, r *http.Request) {
			calls++
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{}`))
		})
		p := &InfoAccessible{
			clientOpts: []client.Opt{
				client.WithHost(srv.URL),
				client.WithHTTPClient(srv.Client()),
				client.WithAPIVersionNegotiation(),
			},
		}

		got, err := p.Check()
		require.NoError(t, err)
		assert.True(t, got)
		assert.True(t, p.Checked)
		assert.True(t, p.Satisfied)
		assert.Equal(t, 1, calls)

		got2, err := p.Check()
		require.NoError(t, err)
		assert.True(t, got2)
		assert.Equal(t, 1, calls)
	})

	t.Run("info api returns 403 forbidden", func(t *testing.T) {
		srv := newMockDockerServer(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"message":"permission denied"}`))
		})
		p := &InfoAccessible{
			clientOpts: []client.Opt{
				client.WithHost(srv.URL),
				client.WithHTTPClient(srv.Client()),
				client.WithAPIVersionNegotiation(),
			},
		}

		got, err := p.Check()
		require.NoError(t, err)
		assert.False(t, got)
		assert.True(t, p.Checked)
		assert.False(t, p.Satisfied)
	})

	t.Run("non-existent socket path returns false without error", func(t *testing.T) {
		p := &InfoAccessible{
			SockPath: "/nonexistent/docker-info-test.sock",
			Timeout:  200 * time.Millisecond,
		}

		got, err := p.Check()
		require.NoError(t, err)
		assert.False(t, got)
		assert.True(t, p.Checked)
		assert.False(t, p.Satisfied)
	})

	t.Run("empty sock path returns false without error", func(t *testing.T) {
		p := &InfoAccessible{}

		got, err := p.Check()
		require.NoError(t, err)
		assert.False(t, got)
		assert.True(t, p.Checked)
	})

	t.Run("sock path func returning error returns false without error", func(t *testing.T) {
		p := &InfoAccessible{
			SockPathFunc: func() (string, error) {
				return "", errors.New("no socket detected")
			},
		}

		got, err := p.Check()
		require.NoError(t, err)
		assert.False(t, got)
		assert.True(t, p.Checked)
	})

	t.Run("sock path func called when sock path empty", func(t *testing.T) {
		called := false
		srv := newMockDockerServer(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{}`))
		})
		p := &InfoAccessible{
			SockPathFunc: func() (string, error) {
				called = true
				return "/mock/docker.sock", nil
			},
			clientOpts: []client.Opt{
				client.WithHost(srv.URL),
				client.WithHTTPClient(srv.Client()),
				client.WithAPIVersionNegotiation(),
			},
		}

		got, err := p.Check()
		require.NoError(t, err)
		assert.True(t, called)
		assert.True(t, got)
	})

	t.Run("hanging server times out", func(t *testing.T) {
		done := make(chan struct{})
		srv := newMockDockerServer(t, func(w http.ResponseWriter, r *http.Request) {
			select {
			case <-r.Context().Done():
			case <-done:
			}
		})
		t.Cleanup(func() { close(done) })

		p := &InfoAccessible{
			Timeout: 100 * time.Millisecond,
			clientOpts: []client.Opt{
				client.WithHost(srv.URL),
				client.WithHTTPClient(srv.Client()),
				client.WithAPIVersionNegotiation(),
			},
		}

		start := time.Now()
		got, err := p.Check()
		elapsed := time.Since(start)
		require.NoError(t, err)
		assert.False(t, got)
		assert.Less(t, elapsed, 2*time.Second)
	})
}
