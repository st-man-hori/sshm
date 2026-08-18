package main

import (
	"fmt"

	"github.com/spf13/cobra"

	"sshm/internal/sshconfig"
	"sshm/internal/ui"
)

var removeCmd = &cobra.Command{
	Use:     "remove [alias]",
	Aliases: []string{"r"},
	Short:   "Remove a host (asks for confirmation)",
	Args:    cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runRemove(args)
	},
}

func runRemove(args []string) error {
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

	entry, err := resolveEntry(cfg, path, alias, "Select a host to remove (type to filter, ↑/↓, Enter):", false, ui.AccentWarning)
	if err != nil {
		return err
	}

	fmt.Println(entry.Block())
	ok, err := ui.Confirm(fmt.Sprintf("Remove %q?", entry.Host), true)
	if err != nil {
		return err
	}
	if !ok {
		fmt.Println("Cancelled.")
		return nil
	}

	cfg.RemoveByHost(entry.Host)
	if err := cfg.Save(); err != nil {
		return err
	}
	fmt.Printf("Removed %q from %s\n", entry.Host, path)
	return nil
}
