// Command sshm is a small wrapper around ~/.ssh/config: it lists Host
// entries (using the comment lines above each Host as a description) and
// lets you connect, create, edit, and delete them interactively.
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"

	"sshm/internal/ui"
)

const usage = `sshm - a friendlier interface to ~/.ssh/config

Usage:
  sshm connect [alias]   Pick a host and ssh into it
  sshm create            Add a new host
  sshm edit [alias]      Edit a host (current values shown as defaults)
  sshm delete [alias]    Delete a host (asks for confirmation)

If [alias] is omitted, an interactive filterable list is shown.
The comment line(s) directly above a Host block are used as its
description in that list.

Config file: $SSHM_CONFIG, or ~/.ssh/config if unset.
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(1)
	}

	cmd, args := os.Args[1], os.Args[2:]
	var err error
	switch cmd {
	case "connect":
		err = runConnect(args)
	case "create":
		err = runCreate(args)
	case "edit":
		err = runEdit(args)
	case "delete":
		err = runDelete(args)
	case "-h", "--help", "help":
		fmt.Print(usage)
		return
	default:
		fmt.Fprintf(os.Stderr, "sshm: unknown command %q\n\n%s", cmd, usage)
		os.Exit(1)
	}

	if err == nil {
		return
	}

	var exitErr *exec.ExitError
	switch {
	case errors.Is(err, ui.ErrCancelled):
		fmt.Fprintln(os.Stderr, "cancelled")
		os.Exit(1)
	case errors.As(err, &exitErr):
		// ssh already reported its own error; just mirror its exit code.
		os.Exit(exitErr.ExitCode())
	default:
		fmt.Fprintf(os.Stderr, "sshm: %v\n", err)
		os.Exit(1)
	}
}
