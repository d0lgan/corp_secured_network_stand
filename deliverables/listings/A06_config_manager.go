// Листинг А.06 — компонент ConfigManager (управление xray/config.json)
// Из файла: internal/services/xray/config.go
// Версия проекта: a5426e9

package xray

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"sync"
)

type ClientEntry struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Flow  string `json:"flow"`
}

type ConfigManager struct {
	path string
	mu   sync.Mutex
	log  *slog.Logger
}

func NewConfigManager(path string, log *slog.Logger) *ConfigManager {
	return &ConfigManager{path: path, log: log}
}

func (m *ConfigManager) AddClient(c ClientEntry) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.modify(func(clients []any) ([]any, error) {
		for _, raw := range clients {
			if obj, ok := raw.(map[string]any); ok {
				if id, _ := obj["id"].(string); id == c.ID {
					return nil, fmt.Errorf("client %s already in config", c.ID)
				}
			}
		}
		clients = append(clients, map[string]any{
			"id":    c.ID,
			"email": c.Email,
			"flow":  c.Flow,
		})
		return clients, nil
	})
}

func (m *ConfigManager) RemoveClientByID(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.modify(func(clients []any) ([]any, error) {
		out := make([]any, 0, len(clients))
		removed := false
		for _, raw := range clients {
			obj, ok := raw.(map[string]any)
			if !ok {
				out = append(out, raw)
				continue
			}
			if s, _ := obj["id"].(string); s == id {
				removed = true
				continue
			}
			out = append(out, raw)
		}
		if !removed {
			return nil, fmt.Errorf("client %s not found in config", id)
		}
		return out, nil
	})
}

func (m *ConfigManager) ListClients() ([]ClientEntry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	clients, _, err := m.readClients()
	if err != nil {
		return nil, err
	}
	out := make([]ClientEntry, 0, len(clients))
	for _, raw := range clients {
		obj, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		id, _ := obj["id"].(string)
		email, _ := obj["email"].(string)
		flow, _ := obj["flow"].(string)
		out = append(out, ClientEntry{ID: id, Email: email, Flow: flow})
	}
	return out, nil
}

func (m *ConfigManager) HasClient(id string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	clients, _, err := m.readClients()
	if err != nil {
		return false, err
	}
	for _, raw := range clients {
		obj, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if s, _ := obj["id"].(string); s == id {
			return true, nil
		}
	}
	return false, nil
}

func (m *ConfigManager) readClients() ([]any, map[string]any, error) {
	raw, err := os.ReadFile(m.path)
	if err != nil {
		return nil, nil, err
	}
	var root map[string]any
	if err := json.Unmarshal(raw, &root); err != nil {
		return nil, nil, fmt.Errorf("xray config: %w", err)
	}
	inbounds, ok := root["inbounds"].([]any)
	if !ok || len(inbounds) == 0 {
		return nil, nil, errors.New("xray config: invalid structure (inbounds)")
	}
	inb0, ok := inbounds[0].(map[string]any)
	if !ok {
		return nil, nil, errors.New("xray config: invalid structure (inbounds[0])")
	}
	settings, ok := inb0["settings"].(map[string]any)
	if !ok {
		return nil, nil, errors.New("xray config: invalid structure (settings)")
	}
	clients, _ := settings["clients"].([]any)
	if clients == nil {
		clients = []any{}
	}
	return clients, root, nil
}

func (m *ConfigManager) modify(fn func([]any) ([]any, error)) error {
	clients, root, err := m.readClients()
	if err != nil {
		return err
	}
	newClients, err := fn(clients)
	if err != nil {
		return err
	}

	inbounds := root["inbounds"].([]any)
	inb0 := inbounds[0].(map[string]any)
	settings := inb0["settings"].(map[string]any)
	settings["clients"] = newClients

	out, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return err
	}

	// WHY: config.json — bind-mounted single file, os.Rename упирается
	// в "device or resource busy". Пишем in-place под mu, фактическая
	// атомарность не нужна (внешних читателей нет, XRay читает после restart).
	f, err := os.OpenFile(m.path, os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Write(out); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	m.log.Info("xray config updated", "path", m.path, "clients", len(newClients))
	return nil
}
