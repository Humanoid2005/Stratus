// Package client calls the worker chunk API.
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
)

const maxAttempts = 2

// CallError is a failed worker call. Status is 0 when the worker could not be reached.
type CallError struct {
	Action string
	Status int
	Err    error
}

func (e *CallError) Error() string {
	return fmt.Sprintf("%s failed (status %d): %v", e.Action, e.Status, e.Err)
}

func (e *CallError) NotFound() bool   { return e.Status == http.StatusNotFound }
func (e *CallError) OutOfSpace() bool { return e.Status == http.StatusInsufficientStorage }

// retryable: connection errors and 5xx (except out-of-space) may succeed on retry.
func (e *CallError) retryable() bool {
	return e.Status == 0 || (e.Status >= 500 && e.Status != http.StatusInsufficientStorage)
}

// WorkerClient talks to workers with short timeouts and bounded retries (FR-S29).
type WorkerClient struct {
	http  *http.Client
	token string
}

func NewWorkerClient(token string) *WorkerClient {
	transport := &http.Transport{
		DialContext:           (&net.Dialer{Timeout: time.Second}).DialContext,
		ResponseHeaderTimeout: 5 * time.Second,
		MaxIdleConnsPerHost:   16,
	}
	return &WorkerClient{http: &http.Client{Transport: transport, Timeout: 10 * time.Second}, token: token}
}

// Put stores a chunk on a worker.
func (c *WorkerClient) Put(ctx context.Context, address string, p model.ChunkPayload) error {
	_, err := c.call(ctx, "PUT "+p.ChunkID, http.MethodPut, chunkURL(address, p.ChunkID), p.StoredBytes,
		map[string]string{
			"Content-Type":      "application/octet-stream",
			"X-Chunk-Version":   strconv.FormatInt(p.Version, 10),
			"X-Stored-Checksum": p.StoredChecksum,
		})
	return err
}

// Get returns a chunk's stored bytes.
func (c *WorkerClient) Get(ctx context.Context, address, chunkID string) ([]byte, error) {
	return c.call(ctx, "GET "+chunkID, http.MethodGet, chunkURL(address, chunkID), nil, nil)
}

// Verify asks the worker to re-hash a chunk and compare it with expected (FR-S39).
func (c *WorkerClient) Verify(ctx context.Context, address, chunkID, expected string) (model.VerifyResult, error) {
	target := chunkURL(address, chunkID) + "/verify?expected=" + url.QueryEscape(expected)
	body, err := c.call(ctx, "VERIFY "+chunkID, http.MethodPost, target, nil, nil)
	var result model.VerifyResult
	if err == nil {
		err = json.Unmarshal(body, &result)
	}
	return result, err
}

// DeleteQuietly is best effort; leftovers are cleaned up later by reconciliation (FR-S27).
func (c *WorkerClient) DeleteQuietly(ctx context.Context, address, chunkID string) bool {
	_, err := c.call(ctx, "DELETE "+chunkID, http.MethodDelete, chunkURL(address, chunkID), nil, nil)
	if err != nil {
		slog.Debug("could not delete chunk", "chunk", chunkID, "worker", address, "error", err)
	}
	return err == nil
}

func (c *WorkerClient) call(ctx context.Context, action, method, target string, body []byte, headers map[string]string) ([]byte, error) {
	var last *CallError
	for attempt := 0; attempt < maxAttempts; attempt++ {
		data, err := c.once(ctx, action, method, target, body, headers)
		if err == nil {
			return data, nil
		}
		last = err
		if !err.retryable() {
			break
		}
	}
	return nil, last
}

func (c *WorkerClient) once(ctx context.Context, action, method, target string, body []byte, headers map[string]string) ([]byte, *CallError) {
	req, err := http.NewRequestWithContext(ctx, method, target, bytes.NewReader(body))
	if err != nil {
		return nil, &CallError{Action: action, Err: err}
	}
	req.Header.Set("X-Internal-Token", c.token)
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, &CallError{Action: action, Err: err}
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, &CallError{Action: action, Err: err}
	}
	if resp.StatusCode >= 300 {
		return nil, &CallError{Action: action, Status: resp.StatusCode, Err: fmt.Errorf("%s", data)}
	}
	return data, nil
}

func chunkURL(address, chunkID string) string {
	return address + "/internal/chunks/" + url.PathEscape(chunkID)
}
