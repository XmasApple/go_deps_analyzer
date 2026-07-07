package modparse

import (
	"bufio"
	"strings"

	"go_deps_analyzer/types"
)

func Parse(data []byte) (types.ModuleInfo, []types.DepInfo, error) {
	var mod types.ModuleInfo
	var deps []types.DepInfo

	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	inRequire := false
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if strings.HasPrefix(line, "module ") {
			mod.Name = strings.TrimSpace(strings.TrimPrefix(line, "module"))
			continue
		}

		if strings.HasPrefix(line, "go ") {
			mod.GoVersion = strings.TrimSpace(strings.TrimPrefix(line, "go"))
			continue
		}

		if line == "require (" {
			inRequire = true
			continue
		}

		if line == ")" {
			inRequire = false
			continue
		}

		if strings.HasPrefix(line, "//") {
			if strings.Contains(line, "indirect") && len(deps) > 0 {
				deps[len(deps)-1].Indirect = true
			}
			continue
		}

		if inRequire && strings.Contains(line, "/") {
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				path := parts[0]
				version := strings.TrimPrefix(parts[1], "(")
				deps = append(deps, types.DepInfo{
					Path:        path,
					Version:     version,
					Indirect:    false,
					UpdateAvail: false,
				})
			}
		}

		if strings.HasPrefix(line, "require ") {
			parts := strings.Fields(line)
			if len(parts) >= 3 {
				path := parts[1]
				version := strings.TrimPrefix(parts[2], "(")
				deps = append(deps, types.DepInfo{
					Path:        path,
					Version:     version,
					Indirect:    false,
					UpdateAvail: false,
				})
			}
		}
	}

	return mod, deps, scanner.Err()
}
