package main

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"sshm/internal/sshconfig"
	"sshm/internal/ui"
)

var connectCmd = &cobra.Command{
	Use:     "connect [alias]",
	Aliases: []string{"c"},
	Short:   "Pick a host and ssh into it",
	Args:    cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runConnect(args)
	},
}

func runConnect(args []string) error {
	var alias string
	if len(args) > 0 {
		alias = args[0]
	}

	path, err := configPath()
	if err != nil {
		return err
	}
	cfg, err := sshconfig.Load(path)
	if err != nil {
		return err
	}

	entry, err := resolveEntry(cfg, path, alias, "Select a host to connect to (type to filter, ↑/↓, Enter):", true, ui.AccentDefault)
	if err != nil {
		return err
	}

	ssh, err := exec.LookPath("ssh")
	if err != nil {
		return err
	}
	target := entry.PrimaryHost()
	c := exec.Command(ssh, target)

	if !term.IsTerminal(int(os.Stdin.Fd())) {
		// Not running interactively (piped/scripted) — plain passthrough,
		// no spinner or pty needed.
		c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
		return c.Run()
	}

	return runInteractive(c, fmt.Sprintf("Connecting to %s...", target))
}
