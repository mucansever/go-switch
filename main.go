package main

import (
	"fmt"
	"go-switch/cmd"
	"os"
)

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "inspect":
			cmd.Inspect(os.Args[2:])
			return
		case "run":
			cmd.Run(os.Args[2:])
			return
		}
	}

	// default to run when no subcommand is given
	if len(os.Args) == 1 {
		cmd.Run(os.Args[1:])
		return
	}

	fmt.Fprintf(os.Stderr, "unknown subcommand %q\n\nusage:\n  go-switch [run] [-ports tap0,tap1] [-sock /tmp/go-switch.sock]\n  go-switch inspect   [-sock /tmp/go-switch.sock]\n")
	os.Exit(1)
}
