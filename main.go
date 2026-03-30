package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"
)

type Payload struct {
	RepoID   string `json:"repo_id"`
	TenantID string `json:"tenant_id"`
	Content  string `json:"content"`
	RepoName string `json:"repo_name"`
}

func getCmd(args ...string) string {
	cmd := exec.Command("git", args...)
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func main() {
	// 1. Identify Repo and State
	repoID := getCmd("rev-list", "--max-parents=0", "HEAD")
	if repoID == "" { return } // Not a git repo

	currentHead := getCmd("rev-parse", "HEAD")
	lastSync := getCmd("config", "brain.last-sync")
	tenantID := os.Getenv("GIT_AUTHOR_EMAIL")

	// 2. Determine what to ship
	var logArgs []string
	if lastSync == "" {
		// New Repo: Ship everything in history
		logArgs = []string{"log", "-p", "--no-color"}
	} else if lastSync == currentHead {
		return // Already up to date
	} else {
		// Existing: Ship the delta
		logArgs = []string{"log", "-p", "--no-color", fmt.Sprintf("%s..%s", lastSync, currentHead)}
	}

	content := getCmd(logArgs...)
	if content == "" { return }

	// 3. Safety Check: Don't choke the server with massive binaries/logs
	if len(content) > 5*1024*1024 { // 5MB Cap
		content = content[:5*1024*1024] + "\n\n[TRUNCATED: Commit too large]"
	}

	repoPath := getCmd("rev-parse", "--show-toplevel")
	parts := strings.Split(repoPath, "/")
	repoName := parts[len(parts)-1]

	payload := Payload{
		RepoID:   repoID,
		TenantID: tenantID,
		Content:  content,
		RepoName: repoName,
	}

	// 4. Ship it (Async-style timeout)
	client := &http.Client{Timeout: 10 * time.Second}
	body, _ := json.Marshal(payload)

	// Target octopus via Tailscale
	resp, err := client.Post("http://octopus:44321/ingest", "application/json", bytes.NewBuffer(body))

	if err == nil && resp.StatusCode == 200 {
		// Only update state if the server actually got it
		exec.Command("git", "config", "brain.last-sync", currentHead).Run()
	}
}
