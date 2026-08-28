package server

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/komari-monitor/komari-agent/dnsresolver"
	v2 "github.com/komari-monitor/komari-agent/protocol/v2"
	"github.com/komari-monitor/komari-agent/ws"
)

const remoteOperationDisabledMessage = "Remote shell, command execution, and remote probing are disabled in this build."

// NewTask preserves the original task-result protocol but never executes the
// command supplied by the management server.
func NewTask(taskID, _ string) {
	if taskID == "" {
		return
	}
	log.Printf("Rejected remote command task %s", taskID)
	uploadTaskResult(taskID, remoteOperationDisabledMessage, -1, time.Now())
}

func uploadTaskResult(taskID, result string, exitCode int, finishedAt time.Time) {
	payload := map[string]interface{}{
		"task_id":     taskID,
		"result":      result,
		"exit_code":   exitCode,
		"finished_at": finishedAt,
	}

	jsonData, _ := json.Marshal(payload)
	endpoint := strings.TrimSuffix(flags.Endpoint, "/") + "/api/clients/task/result?token=" + flags.Token

	client := dnsresolver.GetHTTPClientWithPreference(30*time.Second, flags.PreferIPVersion)
	maxRetry := flags.MaxRetries
	for attempt := 0; attempt <= maxRetry; attempt++ {
		req, err := http.NewRequest("POST", endpoint, bytes.NewReader(jsonData))
		if err != nil {
			log.Printf("Failed to create task result request: %v", err)
			return
		}
		req.Header.Set("Content-Type", "application/json")

		resp, err := client.Do(req)
		if resp != nil {
			_, _ = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
		}
		if err == nil && resp != nil && resp.StatusCode == http.StatusOK {
			return
		}
		if attempt == maxRetry {
			if err != nil {
				log.Printf("Failed to upload task result: %v", err)
			} else if resp != nil {
				log.Printf("Failed to upload task result: %s", resp.Status)
			}
			return
		}
		log.Printf("Failed to upload task result, retrying %d/%d", attempt+1, maxRetry)
		time.Sleep(2 * time.Second)
	}
}

// NewPingTask keeps the v1/v2 response shape but never resolves or connects to
// the management-server-supplied target. -1 is the protocol's unavailable/loss
// value.
func NewPingTask(conn *ws.SafeConn, protocolVersion int, taskID uint, pingType, _ string) {
	if taskID == 0 {
		log.Printf("Invalid task ID: %d", taskID)
		return
	}

	log.Printf("Rejected remote %s probe task %d", pingType, taskID)
	finishedAt := time.Now()
	payload := map[string]interface{}{
		"type":        "ping_result",
		"task_id":     taskID,
		"ping_type":   pingType,
		"value":       -1,
		"finished_at": finishedAt,
	}
	var wsPayload interface{} = payload
	if protocolVersion >= 2 {
		wsPayload = v2.BuildPingResultPayload(taskID, pingType, -1, finishedAt)
	}
	if conn == nil {
		if protocolVersion >= 2 {
			if err := postV2RPC(wsPayload); err != nil {
				log.Printf("Failed to upload disabled ping result over POST: %v", err)
			}
		}
		return
	}
	if err := conn.WriteJSON(wsPayload); err != nil {
		log.Printf("Failed to write disabled ping result to WebSocket: %v", err)
	}
}

func postV2RPC(payload interface{}) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	endpoint := strings.TrimSuffix(flags.Endpoint, "/") + "/api/clients/v2/rpc?token=" + flags.Token
	compressed := false
	if !flags.DisableCompression {
		if gz, err := gzipBytes(body); err == nil {
			body = gz
			compressed = true
		}
	}
	req, err := http.NewRequest("POST", endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if compressed {
		req.Header.Set("Content-Encoding", "gzip")
	}
	client := dnsresolver.GetHTTPClientWithPreference(30*time.Second, flags.PreferIPVersion)
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return &httpStatusError{StatusCode: resp.StatusCode, Status: resp.Status, Body: string(body)}
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	return nil
}

func gzipBytes(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write(data); err != nil {
		_ = zw.Close()
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
