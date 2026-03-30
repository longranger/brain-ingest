package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
)

type Payload struct {
	RepoID   string `json:"repo_id"`
	TenantID string `json:"tenant_id"`
	Content  string `json:"content"`
	RepoName string `json:"repo_name"`
}

func getCmd(args ...string) string {
	out, err := exec.Command("git", args...).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func main() {
	// 1. Immutable Repo ID (The Root SHA)
	repoID := getCmd("rev-list", "--max-parents=0", "HEAD")
	if repoID == "" {
		fmt.Println("Not a git repo or no commits found.")
		return
	}

	// 2. Identity (Pulled from Env set by your Devenv/Flake)
	tenantID := os.Getenv("GIT_AUTHOR_EMAIL")

	// 3. The Content (Message + Diff Summary)
	commitMsg := getCmd("log", "-1", "--pretty=%B")
	diffSummary := getCmd("diff", "--stat", "HEAD~1", "HEAD")

	fullContent := fmt.Sprintf("COMMIT MESSAGE:\n%s\n\nCHANGES:\n%s", commitMsg, diffSummary)

	// 4. Repo Name (for human reference)
	repoPath := getCmd("rev-parse", "--show-toplevel")
	pathParts := strings.Split(repoPath, "/")
	repoName := pathParts[len(pathParts)-1]

	payload := Payload{
		RepoID:   repoID,
		TenantID: tenantID,
		Content:  fullContent,
		RepoName: repoName,
	}

	// 5. Send to the Framework (Replace with your Tailscale IP)
	target := "http://100.x.y.z:44321/ingest"
	body, _ := json.Marshal(payload)

	_, err := http.Post(target, "application/json", bytes.NewBuffer(body))
	if err != nil {
		fmt.Printf("Failed to ship to brain: %v\n", err)
	}
}
