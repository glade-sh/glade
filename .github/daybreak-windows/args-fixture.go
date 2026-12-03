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
