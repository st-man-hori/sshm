package main

import (
	"os"
	"os/exec"

	"github.com/spf13/cobra"

	"sshm/internal/sshconfig"
)

var connectCmd = &cobra.Command{
	Use:   "connect [alias]",
	Short: "Pick a host and ssh into it",
	Args:  cobra.MaximumNArgs(1),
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

	entry, err := resolveEntry(cfg, path, alias, "Select a host to connect to (type to filter, ↑/↓, Enter):", true)
	if err != nil {
		return err
	}

	ssh, err := exec.LookPath("ssh")
	if err != nil {
		return err
	}
	c := exec.Command(ssh, entry.PrimaryHost())
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	return c.Run()
}
