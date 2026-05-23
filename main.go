package main

import (
	"fmt"
	"os"

	"github.com/mounir/supaclone/cmd"
)

var version = "0.1.0-alpha"

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--version" {
		fmt.Printf("supaclone v%s\n", version)
		os.Exit(0)
	}

	cmd.Execute()
}
