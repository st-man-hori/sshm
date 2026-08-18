package main

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"sshm/internal/sshconfig"
	"sshm/internal/ui"
)

var addCmd = &cobra.Command{
	Use:     "add",
	Aliases: []string{"a"},
	Short:   "Add a new host",
	Args:    cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runAdd()
	},
}

func runAdd() error {
	path, err := configPath()
	if err != nil {
		return err
	}
	cfg, err := sshconfig.Load(path)
	if err != nil {
		return err
	}

	fmt.Println("Add a new SSH host (Ctrl-C to cancel)")
	chain := &ui.Chain{}
	host := chain.Ask("Host alias")
	description := chain.Ask("Description (optional)")
	hostname := chain.Ask("HostName (hostname or IP)")
	user := chain.Ask("User (optional)")
	port := chain.Ask("Port (optional, default 22)")
	identity := chain.Ask("IdentityFile (optional, e.g. ~/.ssh/id_ed25519)")
	if chain.Err != nil {
		return chain.Err
	}

	host = strings.TrimSpace(host)
	if host == "" {
		return fmt.Errorf("host alias is required")
	}
	if strings.ContainsAny(host, " \t") {
		return fmt.Errorf("host alias must not contain spaces")
	}
	if hostname == "" {
		return fmt.Errorf("HostName is required")
	}
	if cfg.FindByHost(host) != nil {
		return fmt.Errorf("a host named %q already exists (use `sshm edit %s`)", host, host)
	}

	entry := &sshconfig.Entry{Description: description, Host: host}
	entry.Set("HostName", hostname)
	entry.Set("User", user)
	entry.Set("Port", port)
	entry.Set("IdentityFile", identity)
	cfg.Entries = append(cfg.Entries, entry)

	if err := cfg.Save(); err != nil {
		return err
	}
	fmt.Printf("Added %q to %s\n", host, path)
	return nil
}
