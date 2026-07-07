package main

import (
	"fmt"
	"os"
	"path/filepath"

	"go_deps_analyzer/deps"
	"go_deps_analyzer/modparse"
	"go_deps_analyzer/output"
	"go_deps_analyzer/repo"
	"go_deps_analyzer/types"
)

func main() {
	if len(os.Args) < 2 {
		_, _ = fmt.Fprintf(os.Stderr, "Usage: %s <git-repo-url-or-path>\n", os.Args[0])
		os.Exit(1)
	}

	repoAddr := os.Args[1]

	dir, cleanup, err := repo.Resolve(repoAddr)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	if cleanup != nil {
		defer cleanup()
	}

	info, rawDeps, err := readModule(dir)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "Error analyzing module: %v\n", err)
		os.Exit(1)
	}

	updatedDeps, err := deps.CheckLatest(dir, rawDeps)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "Warning: could not check latest versions: %v\n", err)
		info.Deps = rawDeps
		output.Print(info, rawDeps)
		return
	}

	info.Deps = updatedDeps
	output.Print(info, updatedDeps)
}

func readModule(dir string) (types.ModuleInfo, []types.DepInfo, error) {
	goModPath := filepath.Join(dir, "go.mod")
	data, err := os.ReadFile(goModPath)
	if err != nil {
		return types.ModuleInfo{}, nil, fmt.Errorf("cannot read go.mod: %w", err)
	}

	return modparse.Parse(data)
}
