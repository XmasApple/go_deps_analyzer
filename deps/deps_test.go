package deps

import (
	"testing"

	"go_deps_analyzer/types"
)

func newDep(path, version string) types.DepInfo {
	return types.DepInfo{Path: path, Version: version, UpdateAvail: false}
}

func TestHasUpdates_NoUpdates(t *testing.T) {
	deps := []types.DepInfo{
		newDep("github.com/a", "v1.0.0"),
		newDep("github.com/b", "v2.0.0"),
	}
	if HasUpdates(deps) {
		t.Error("expected no updates")
	}
}

func TestHasUpdates_HasUpdate(t *testing.T) {
	deps := []types.DepInfo{
		newDep("github.com/a", "v1.0.0"),
		{Path: "github.com/b", Version: "v2.0.0", UpdateAvail: true},
	}
	if !HasUpdates(deps) {
		t.Error("expected updates to be available")
	}
}

func TestHasUpdates_Empty(t *testing.T) {
	var deps []types.DepInfo
	if HasUpdates(deps) {
		t.Error("expected no updates for empty slice")
	}
}

func TestFilterUpdatable_NoUpdates(t *testing.T) {
	deps := []types.DepInfo{newDep("github.com/a", "v1.0.0")}
	result := FilterUpdatable(deps)
	if len(result) != 0 {
		t.Errorf("expected 0 updatable, got %d", len(result))
	}
}

func TestFilterUpdatable_SomeUpdates(t *testing.T) {
	deps := []types.DepInfo{
		newDep("github.com/a", "v1.0.0"),
		{Path: "github.com/b", Version: "v2.0.0", UpdateAvail: true},
		{Path: "github.com/c", Version: "v3.0.0", UpdateAvail: true},
	}
	result := FilterUpdatable(deps)
	if len(result) != 2 {
		t.Errorf("expected 2 updatable, got %d", len(result))
	}
	for _, d := range result {
		if !d.UpdateAvail {
			t.Errorf("expected all results to have UpdateAvail=true, got %+v", d)
		}
	}
}

func TestFilterUpdatable_AllUpdates(t *testing.T) {
	deps := []types.DepInfo{
		{Path: "github.com/a", Version: "v1.0.0", UpdateAvail: true},
		{Path: "github.com/b", Version: "v2.0.0", UpdateAvail: true},
	}
	result := FilterUpdatable(deps)
	if len(result) != 2 {
		t.Errorf("expected 2 updatable, got %d", len(result))
	}
}

func TestFilterUpdatable_Empty(t *testing.T) {
	var deps []types.DepInfo
	result := FilterUpdatable(deps)
	if len(result) != 0 {
		t.Errorf("expected 0 updatable, got %d", len(result))
	}
}
