package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/humanoid/mini-cloud-store/worker-node/internal/config"
	"github.com/humanoid/mini-cloud-store/worker-node/internal/model"
)

// RegistrationService registers with the Coordinator, then sends heartbeats (FR-S23, FR-S24).
// It re-registers whenever the Coordinator no longer recognises this worker.
type RegistrationService struct {
	cfg        config.Config
	chunks     *ChunkService
	http       *http.Client
	registered bool
}

func NewRegistrationService(cfg config.Config, chunks *ChunkService) *RegistrationService {
	return &RegistrationService{cfg: cfg, chunks: chunks, http: &http.Client{Timeout: 5 * time.Second}}
}

// Run ticks until ctx is cancelled.
func (s *RegistrationService) Run(ctx context.Context) {
	ticker := time.NewTicker(s.cfg.HeartbeatInterval)
	defer ticker.Stop()
	for {
		s.tick()
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (s *RegistrationService) tick() {
	var status int
	var err error
	if s.registered {
		status, err = s.post("/internal/workers/heartbeat", model.HeartbeatRequest{
			WorkerID: s.cfg.WorkerID, CapacityBytes: s.chunks.CapacityBytes(), UsedBytes: s.chunks.UsedBytes(),
		})
	} else {
		status, err = s.register()
	}
	switch {
	case err != nil:
		slog.Warn("coordinator unreachable", "error", err)
	case status == http.StatusNotFound || status == http.StatusConflict:
		slog.Info("coordinator asked worker to re-register", "worker", s.cfg.WorkerID)
		s.registered = false
	case status >= 300:
		slog.Warn("coordinator rejected request", "status", status)
	}
}

func (s *RegistrationService) register() (int, error) {
	inventory, err := s.chunks.Inventory()
	if err != nil {
		return 0, err
	}
	status, err := s.post("/internal/workers/register", model.RegisterRequest{
		WorkerID: s.cfg.WorkerID, Address: s.cfg.Address, CapacityBytes: s.chunks.CapacityBytes(),
		UsedBytes: s.chunks.UsedBytes(), Chunks: inventory,
	})
	if err == nil && status < 300 {
		s.registered = true
		slog.Info("registered with coordinator", "worker", s.cfg.WorkerID, "chunks", len(inventory))
	}
	return status, err
}

func (s *RegistrationService) post(path string, body any) (int, error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return 0, err
	}
	req, err := http.NewRequest(http.MethodPost, s.cfg.CoordinatorURL+path, bytes.NewReader(payload))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Internal-Token", s.cfg.InternalToken)
	resp, err := s.http.Do(req)
	if err != nil {
		return 0, fmt.Errorf("POST %s: %w", path, err)
	}
	resp.Body.Close()
	return resp.StatusCode, nil
}
