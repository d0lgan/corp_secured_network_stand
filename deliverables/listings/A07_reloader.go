// Листинг А.07 — компонент Reloader (рестарт XRay через Docker API)
// Из файла: internal/services/xray/reload.go
// Версия проекта: a5426e9

package xray

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"time"
)

type Reloader struct {
	socketPath    string
	containerName string
	client        *http.Client
	log           *slog.Logger
}

func NewReloader(socketPath, containerName string, log *slog.Logger) *Reloader {
	transport := &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, "unix", socketPath)
		},
	}
	return &Reloader{
		socketPath:    socketPath,
		containerName: containerName,
		client:        &http.Client{Transport: transport, Timeout: 30 * time.Second},
		log:           log,
	}
}

func (r *Reloader) Restart(ctx context.Context) error {
	url := fmt.Sprintf("http://docker/containers/%s/restart?t=2", r.containerName)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, nil)
	if err != nil {
		return err
	}
	start := time.Now()
	resp, err := r.client.Do(req)
	if err != nil {
		return fmt.Errorf("docker restart: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	switch resp.StatusCode {
	case http.StatusNoContent, http.StatusNotModified:
		r.log.Info("xray container restarted", "container", r.containerName, "status", resp.StatusCode, "took_ms", time.Since(start).Milliseconds())
		return nil
	default:
		return fmt.Errorf("docker restart: status=%d body=%s", resp.StatusCode, string(body))
	}
}
