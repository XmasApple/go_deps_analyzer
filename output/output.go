package output

import (
	"fmt"
	"strings"

	"go_deps_analyzer/deps"
	"go_deps_analyzer/types"
)

func Print(info types.ModuleInfo, depsList []types.DepInfo) {
	fmt.Println("=== Go Module Dependency Analysis ===")
	fmt.Println()
	fmt.Printf("Module:    %s\n", info.Name)
	fmt.Printf("Go Version: %s\n", info.GoVersion)
	fmt.Println()

	if len(depsList) == 0 {
		fmt.Println("No dependencies found.")
		return
	}

	if !deps.HasUpdates(depsList) {
		fmt.Println("All dependencies are up to date.")
		return
	}

	updatable := deps.FilterUpdatable(depsList)
	fmt.Println()
	fmt.Println("=== Updatable Dependencies ===")
	printTable(updatable)
}

func printTable(depsList []types.DepInfo) {
	fmt.Printf("%-5s %-40s %-15s %-15s\n", "#", "Path", "Current", "Latest")
	fmt.Println(strings.Repeat("-", 80))
	for i, d := range depsList {
		indirect := ""
		if d.Indirect {
			indirect = " (indirect)"
		}
		fmt.Printf("%-5d %-40s %-15s %-15s%s\n", i+1, d.Path, d.Version, d.Latest, indirect)
	}
}
