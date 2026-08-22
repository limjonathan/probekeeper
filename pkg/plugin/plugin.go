package plugin

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"time"
)

type ProbeSpec struct {
	Target    string         `json:"target"`
	TimeoutMS int64          `json:"timeout_ms"`
	Params    map[string]any `json:"params,omitempty"`
}

type ProbeResult struct {
	OK    bool           `json:"ok"`
	Vars  map[string]any `json:"vars,omitempty"`
	Error string         `json:"error,omitempty"`
}

func RunProbe(ctx context.Context, execPath string, spec ProbeSpec) (ProbeResult, error) {
	result := ProbeResult{}
	input, err := json.Marshal(spec)
	if err != nil {
		return result, fmt.Errorf("encoding spec: %w", err)
	}
	cmdCtx, cancel := context.WithTimeout(ctx, time.Duration(spec.TimeoutMS)*time.Millisecond)
	defer cancel()
	cmd := exec.CommandContext(cmdCtx, execPath)
	cmd.Stdin = bytes.NewReader(input)
	cmd.WaitDelay = 2 * time.Second
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := sanitize(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return result, fmt.Errorf("plugin %s failed: %s", filepathBase(execPath), msg)
	}
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		return result, fmt.Errorf("plugin %s wrote invalid JSON: %w", filepathBase(execPath), err)
	}
	if !result.OK && result.Error == "" {
		result.Error = "check failed"
	}
	return result, nil
}

type AlertPayload struct {
	Service  string `json:"service"`
	Title    string `json:"title"`
	Body     string `json:"body"`
	Severity string `json:"severity"`
}

func SendAlert(ctx context.Context, execPath string, payload AlertPayload) error {
	input, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encoding payload: %w", err)
	}
	cmd := exec.CommandContext(ctx, execPath)
	cmd.Stdin = bytes.NewReader(input)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := sanitize(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return fmt.Errorf("plugin %s failed: %s", filepathBase(execPath), msg)
	}
	return nil
}
