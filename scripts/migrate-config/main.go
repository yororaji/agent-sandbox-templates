package main

import (
	"fmt"
	"os"

	"github.com/yororaji/agent-sandbox-templates/internal/pisbx"
)

func main() {
	if err := pisbx.MigrateConfigs(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
