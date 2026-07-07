package repo

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func Resolve(addr string) (string, func(), error) {
	if abs, ok := asLocalPath(addr); ok {
		return abs, nil, nil
	}

	if !isValidGitURL(addr) {
		return "", nil, fmt.Errorf("invalid repo address: %s", addr)
	}

	return cloneToTemp(context.Background(), addr)
}

func asLocalPath(addr string) (string, bool) {
	if _, err := os.Stat(addr); err != nil {
		return "", false
	}
	abs, _ := filepath.Abs(addr)
	return abs, true
}

func isValidGitURL(s string) bool {
	if strings.HasPrefix(s, "git@") || strings.HasPrefix(s, "ssh://") {
		return true
	}

	parsed, err := url.Parse(s)
	if err != nil {
		return false
	}

	scheme := strings.ToLower(parsed.Scheme)
	if scheme == "http" || scheme == "https" {
		return parsed.Hostname() != ""
	}

	parts := strings.Split(s, "/")
	if len(parts) >= 2 {
		ext := filepath.Ext(parts[len(parts)-1])
		return ext == ".git" || parts[len(parts)-1] == ".git"
	}
	return false
}

func cloneToTemp(ctx context.Context, url string) (string, func(), error) {
	tmpDir, err := os.MkdirTemp("", "go_deps_analyzer_*")
	if err != nil {
		return "", nil, fmt.Errorf("failed to create temp dir: %w", err)
	}

	cmd := exec.CommandContext(ctx, "git", "clone", "--depth", "1", url, tmpDir)
	out, err := cmd.CombinedOutput()
	if err != nil {
		_ = os.RemoveAll(tmpDir)
		return "", nil, fmt.Errorf("git clone failed: %w\n%s", err, string(out))
	}

	return tmpDir, func() { _ = os.RemoveAll(tmpDir) }, nil
}
