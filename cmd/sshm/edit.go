package main

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"sshm/internal/sshconfig"
	"sshm/internal/ui"
)

var editCmd = &cobra.Command{
	Use:     "edit [alias]",
	Aliases: []string{"e"},
	Short:   "Edit a host (current values shown as defaults)",
	Args:    cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runEdit(args)
	},
}

func runEdit(args []string) error {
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

	entry, err := resolveEntry(cfg, path, alias, "Select a host to edit (type to filter, ↑/↓, Enter):", false, ui.AccentDefault)
	if err != nil {
		return err
	}

	fmt.Printf("Editing %q — Enter keeps the current value, '-' clears an optional field\n", entry.Host)
	hostname, _ := entry.Get("HostName")
	user, _ := entry.Get("User")
	port, _ := entry.Get("Port")
	identity, _ := entry.Get("IdentityFile")

	chain := &ui.Chain{}
	newHost := chain.AskDefault("Host alias", entry.Host)
	newDescription := chain.AskDefault("Description", entry.Description)
	newHostname := chain.AskDefault("HostName", hostname)
	newUser := chain.AskDefault("User", user)
	newPort := chain.AskDefault("Port", port)
	newIdentity := chain.AskDefault("IdentityFile", identity)
	if chain.Err != nil {
		return chain.Err
	}

	newHost = strings.TrimSpace(newHost)
	if newHost == "" {
		return fmt.Errorf("host alias is required")
	}
	if strings.ContainsAny(newHost, " \t") {
		return fmt.Errorf("host alias must not contain spaces")
	}
	if newHostname == "" {
		return fmt.Errorf("HostName is required")
	}
	if newHost != entry.Host && cfg.FindByHost(newHost) != nil {
		return fmt.Errorf("a host named %q already exists", newHost)
	}

	entry.Host = newHost
	entry.Description = newDescription
	entry.Set("HostName", newHostname)
	entry.Set("User", newUser)
	entry.Set("Port", newPort)
	entry.Set("IdentityFile", newIdentity)

	if err := cfg.Save(); err != nil {
		return err
	}
	fmt.Printf("Updated %q in %s\n", newHost, path)
	return nil
}
