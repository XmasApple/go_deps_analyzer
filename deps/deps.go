package deps

import (
	"encoding/json"
	"os/exec"

	"go_deps_analyzer/types"
)

func CheckLatest(dir string, deps []types.DepInfo) ([]types.DepInfo, error) {
	updatedDeps := make([]types.DepInfo, len(deps))
	copy(updatedDeps, deps)

	for i := range updatedDeps {
		if updatedDeps[i].Path == "" {
			continue
		}

		cmd := exec.Command("go", "list", "-m", "-json", updatedDeps[i].Path+"@latest")
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			continue
		}

		var m struct {
			Path    string `json:"Path"`
			Version string `json:"Version"`
			Time    string `json:"Time"`
		}
		if err := json.Unmarshal(out, &m); err != nil || m.Path == "" {
			continue
		}

		updatedDeps[i].Latest = m.Version
		updatedDeps[i].UpdateTime = m.Time
		if updatedDeps[i].Version != "" && updatedDeps[i].Version != "v0.0.0-..." && updatedDeps[i].Version != m.Version {
			updatedDeps[i].UpdateAvail = true
		}
	}

	return updatedDeps, nil
}

func HasUpdates(deps []types.DepInfo) bool {
	for _, d := range deps {
		if d.UpdateAvail {
			return true
		}
	}
	return false
}

func FilterUpdatable(deps []types.DepInfo) []types.DepInfo {
	var result []types.DepInfo
	for _, d := range deps {
		if d.UpdateAvail {
			result = append(result, d)
		}
	}
	return result
}
