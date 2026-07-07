package modparse

import (
	"testing"

	"go_deps_analyzer/types"
)

func TestParse_ModuleName(t *testing.T) {
	data := []byte("module github.com/example/repo\n\ngo 1.21\n")
	mod, _, err := Parse(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mod.Name != "github.com/example/repo" {
		t.Errorf("expected module github.com/example/repo, got %s", mod.Name)
	}
}

func TestParse_GoVersion(t *testing.T) {
	data := []byte("module example/test\n\ngo 1.25\n")
	mod, _, err := Parse(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mod.GoVersion != "1.25" {
		t.Errorf("expected go version 1.25, got %s", mod.GoVersion)
	}
}

func TestParse_RequireBlock(t *testing.T) {
	data := []byte(`module example/test

go 1.25

require (
	github.com/gin-gonic/gin v1.9.1
	golang.org/x/text v0.14.0
)
`)
	_, deps, err := Parse(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(deps) != 2 {
		t.Fatalf("expected 2 deps, got %d", len(deps))
	}
	if deps[0].Path != "github.com/gin-gonic/gin" || deps[0].Version != "v1.9.1" {
		t.Errorf("unexpected dep: %+v", deps[0])
	}
	if deps[1].Path != "golang.org/x/text" || deps[1].Version != "v0.14.0" {
		t.Errorf("unexpected dep: %+v", deps[1])
	}
}

func TestParse_RequireSingleLine(t *testing.T) {
	data := []byte(`module example/test

go 1.25

require github.com/example/lib v2.0.0
`)
	_, deps, err := Parse(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(deps) != 1 {
		t.Fatalf("expected 1 dep, got %d", len(deps))
	}
	if deps[0].Path != "github.com/example/lib" || deps[0].Version != "v2.0.0" {
		t.Errorf("unexpected dep: %+v", deps[0])
	}
}

func TestParse_IndirectMarksLastDep(t *testing.T) {
	data := []byte(`module example/test

go 1.25

require (
	github.com/gin-gonic/gin v1.9.1
	// indirect
	golang.org/x/text v0.14.0
)
`)
	_, deps, err := Parse(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(deps) != 2 {
		t.Fatalf("expected 2 deps, got %d", len(deps))
	}
	if !deps[0].Indirect {
		t.Errorf("expected first dep to be indirect (comment marks previous)")
	}
	if deps[1].Indirect {
		t.Errorf("expected second dep to not be indirect")
	}
}

func TestParse_IndirectAtEnd(t *testing.T) {
	data := []byte(`module example/test

go 1.25

require (
	github.com/gin-gonic/gin v1.9.1
	golang.org/x/text v0.14.0
	// indirect
)
`)
	_, deps, err := Parse(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(deps) != 2 {
		t.Fatalf("expected 2 deps, got %d", len(deps))
	}
	if deps[0].Indirect {
		t.Errorf("expected first dep to not be indirect")
	}
	if !deps[1].Indirect {
		t.Errorf("expected second dep to be indirect (comment marks last)")
	}
}

func TestParse_Empty(t *testing.T) {
	data := []byte("module example/test\n\ngo 1.25\n")
	mod, deps, err := Parse(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mod.Name != "example/test" {
		t.Errorf("expected module example/test, got %s", mod.Name)
	}
	if len(deps) != 0 {
		t.Errorf("expected no deps, got %d", len(deps))
	}
}

func TestParse_IndirectCaseSensitive(t *testing.T) {
	data := []byte(`module example/test

go 1.25

require (
	github.com/example/lib v1.0.0 // Indirect
)
`)
	_, deps, err := Parse(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(deps) != 1 || deps[0].Indirect {
		t.Errorf("expected dep to not be indirect (case sensitive)")
	}
}

func TestParse_VerifyDepInfoDefaults(t *testing.T) {
	deps := []types.DepInfo{{Path: "test", Version: "v1.0.0"}}
	if deps[0].Latest != "" || deps[0].UpdateTime != "" || deps[0].UpdateAvail {
		t.Error("expected default values to be zero")
	}
}
