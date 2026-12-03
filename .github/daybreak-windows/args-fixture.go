package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		return
	}
	switch args[0] {
	case "version":
		fmt.Println("glade v0.3.19")
	case "config":
		if len(args) != 5 || args[1] != "show" || args[2] != "--project" || args[4] != "--json" {
			return
		}
		if err := json.NewEncoder(os.Stdout).Encode(map[string]any{
			"schemaVersion": "1.0",
			"command":       "config show",
			"status":        "passed",
			"exitCode":      0,
			"data": map[string]any{
				"projectRoot":      args[3],
				"configFound":      false,
				"packageDirs":      []string{"force-app"},
				"sourceApiVersion": "65.0",
			},
		}); err != nil {
			panic(err)
		}
	case "tui":
		payload, err := json.Marshal(args)
		if err != nil {
			panic(err)
		}
		if err := os.WriteFile(os.Getenv("GLADE_EDITOR_SMOKE_ARGV"), payload, 0600); err != nil {
			panic(err)
		}
	}
}
