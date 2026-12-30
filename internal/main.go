//go:build !dix

//go:generate dix wire
package main

import (
	"fmt"
	"os"

	"github.com/nagare-agent/nagare/v2/internal/.dix/generated"
)

func main() {
	entry, err := generated.Root()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to initialize application: %v\n", err)
		os.Exit(1)
	}

	if entry == nil {
		fmt.Fprintln(os.Stderr, "failed to initialize application: entrypoint is nil")
		os.Exit(1)
	}

	if err := entry.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "failed to start application: %v\n", err)
		if entry.Logger != nil {
			entry.Logger.Error("application startup failed", "err", err)
		}
		os.Exit(1)
	}
}
