package backend

import (
	"os"
	"strings"
)

var EXTENTION string = ".code-workspace"

func GetWorkspaces(path string) []string {
	entries, err := os.ReadDir(path)
	if err != nil {
		os.Exit(1)
	}

	var workspaces []string
	for _, entry := range entries {
		if !entry.Type().IsRegular() {
			continue
		}
		if strings.HasSuffix(entry.Name(), EXTENTION) {
			workspaces = append(workspaces, entry.Name())
		}
	}

	return workspaces
}
