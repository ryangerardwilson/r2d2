package web

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const (
	proofModel   = "grok-4.7"
	proofTimeout = 90 * time.Second
	// maxProofBytes is the most of grok's stdout a save will trust.
	maxProofBytes = 2 << 20
	proofRules    = "Correct obvious spelling and grammar. Keep the author's voice, meaning, markdown, paragraph breaks, names, and punctuation habits. Leave a clear sentence alone. Do not rewrite, shorten, expand, formalize, or add ideas."
	// proofSystemPair and proofSystemField name the JSON fields grok must return.
	proofSystemPair  = proofRules + " title is the headline and body is the text."
	proofSystemField = proofRules + " text is the field being saved."
	proofPairSchema  = `{"type":"object","additionalProperties":false,"properties":{"body":{"type":"string"},"title":{"type":"string"}},"required":["title","body"]}`
	proofTextSchema  = `{"type":"object","additionalProperties":false,"properties":{"text":{"type":"string"}},"required":["text"]}`
)

var (
	errProof  = errors.New("could not proofread, so this version was not saved")
	errNoGrok = errors.New("grok is not on PATH, so this version was not saved")
)

// proofFunc runs one headless proofread. Tests replace proofRun.
type proofFunc func(system, user, schema string) (string, error)

var proofRun proofFunc = runGrok

type proofPair struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

type proofText struct {
	Text string `json:"text"`
}

// proofPairText corrects a title and a body. An empty pair is saved as typed.
func proofPairText(title, body string) (string, string, error) {
	if strings.TrimSpace(title) == "" && strings.TrimSpace(body) == "" {
		return title, body, nil
	}
	user, err := proofUser(proofPair{Title: title, Body: body})
	if err != nil {
		return "", "", err
	}
	raw, err := proofRun(proofSystemPair, user, proofPairSchema)
	if err != nil {
		return "", "", err
	}
	var out proofPair
	if err := decodeProof(raw, &out); err != nil {
		return "", "", err
	}
	if droppedText(title, out.Title) || droppedText(body, out.Body) || filledText(title, out.Title) || filledText(body, out.Body) {
		return "", "", errProof
	}
	return out.Title, out.Body, nil
}

// proofField corrects one landing field. Links, photo paths, and empty text are saved as typed.
func proofField(key, value string) (string, error) {
	if !proseField(key) || strings.TrimSpace(value) == "" {
		return value, nil
	}
	user, err := proofUser(proofText{Text: value})
	if err != nil {
		return "", err
	}
	raw, err := proofRun(proofSystemField, user, proofTextSchema)
	if err != nil {
		return "", err
	}
	var out proofText
	if err := decodeProof(raw, &out); err != nil {
		return "", err
	}
	if droppedText(value, out.Text) || filledText(value, out.Text) {
		return "", errProof
	}
	return out.Text, nil
}

// proseField is a landing value grok may correct. A link or a photo path is saved as typed.
func proseField(key string) bool {
	switch key {
	case "portrait", "cover", "resource.href":
		return false
	default:
		return !strings.HasSuffix(key, ".url")
	}
}

func proofUser(v any) (string, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return "", errProof
	}
	return string(raw), nil
}

func droppedText(before, after string) bool {
	return strings.TrimSpace(before) != "" && strings.TrimSpace(after) == ""
}

func filledText(before, after string) bool {
	return strings.TrimSpace(before) == "" && strings.TrimSpace(after) != ""
}

func decodeProof(stdout string, dest any) error {
	raw, err := proofPayload(stdout)
	if err != nil {
		return err
	}
	if json.Unmarshal(raw, dest) != nil {
		return errProof
	}
	return nil
}

// proofPayload returns the JSON object grok was asked for. Headless --output-format json
// wraps it in structuredOutput; a bare object is accepted too.
func proofPayload(stdout string) ([]byte, error) {
	stdout = unwrapJSON(stdout)
	if stdout == "" {
		return nil, errProof
	}
	var env struct {
		Text       string          `json:"text"`
		Structured json.RawMessage `json:"structuredOutput"`
	}
	if json.Unmarshal([]byte(stdout), &env) != nil {
		return []byte(stdout), nil
	}
	if raw := structuredBytes(env.Structured); len(raw) > 0 {
		return raw, nil
	}
	if text := unwrapJSON(env.Text); text != "" && strings.HasPrefix(text, "{") {
		return []byte(text), nil
	}
	return []byte(stdout), nil
}

func structuredBytes(raw json.RawMessage) []byte {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return nil
	}
	if raw[0] == '"' {
		var text string
		if json.Unmarshal(raw, &text) != nil || strings.TrimSpace(text) == "" {
			return nil
		}
		return []byte(unwrapJSON(text))
	}
	return raw
}

// unwrapJSON returns s, or the JSON inside a markdown fence when that is what s holds.
func unwrapJSON(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "{") || strings.HasPrefix(s, "[") {
		return s
	}
	if stripped := stripFence(s); strings.HasPrefix(stripped, "{") || strings.HasPrefix(stripped, "[") {
		return stripped
	}
	return s
}

func stripFence(s string) string {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "```") {
		return s
	}
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimPrefix(strings.TrimSpace(s), "json")
	s = strings.TrimSpace(s)
	if i := strings.LastIndex(s, "```"); i >= 0 {
		s = s[:i]
	}
	return strings.TrimSpace(s)
}

// runGrok proofreads in a scratch directory so the CLI does not open this repo.
// --prompt-file is the single-turn prompt. The essay stays in that file, not on the command line.
func runGrok(system, user, schema string) (string, error) {
	if _, err := exec.LookPath("grok"); err != nil {
		return "", errNoGrok
	}
	dir, err := os.MkdirTemp("", "r2d2-proof-")
	if err != nil {
		return "", errProof
	}
	defer os.RemoveAll(dir)
	promptPath := filepath.Join(dir, "prompt.txt")
	systemPath := filepath.Join(dir, "system.txt")
	if err := os.WriteFile(promptPath, []byte(user), 0o600); err != nil {
		return "", errProof
	}
	if err := os.WriteFile(systemPath, []byte(system), 0o600); err != nil {
		return "", errProof
	}
	ctx, cancel := context.WithTimeout(context.Background(), proofTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "grok", grokArgs(dir, promptPath, systemPath, schema)...)
	cmd.Dir = dir
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return killGrok(cmd) }
	cmd.WaitDelay = 2 * time.Second
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = io.Discard
	if err := cmd.Run(); err != nil || stdout.Len() == 0 || stdout.Len() > maxProofBytes {
		return "", errProof
	}
	return stdout.String(), nil
}

func grokArgs(dir, prompt, system, schema string) []string {
	return []string{
		"--cwd", dir,
		"--prompt-file", prompt,
		"--system-prompt-file", system,
		"--json-schema", schema,
		"--output-format", "json",
		"--max-turns", "1",
		"--no-subagents",
		"--disable-web-search",
		"--no-memory",
		"--model", proofModel,
		"--reasoning-effort", "low",
		"--verbatim",
	}
}

func killGrok(cmd *exec.Cmd) error {
	if cmd == nil || cmd.Process == nil {
		return nil
	}
	err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	if errors.Is(err, syscall.ESRCH) {
		return nil
	}
	return err
}
