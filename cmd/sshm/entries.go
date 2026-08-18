package main

import (
	"fmt"

	"sshm/internal/sshconfig"
	"sshm/internal/ui"
)

func itemSub(e *sshconfig.Entry) string {
	sub := e.Description
	if hn, ok := e.Get("HostName"); ok && hn != "" && hn != e.Host {
		if sub != "" {
			sub += "  "
		}
		sub += "(" + hn + ")"
	}
	return sub
}

// resolveEntry finds the entry to act on: by exact alias if one was given
// on the command line, otherwise via an interactive filterable selector.
// connectableOnly restricts the selector to single, literal (non-wildcard)
// hosts, which is what `connect` needs but `edit`/`remove` don't.
func resolveEntry(cfg *sshconfig.Config, path, alias, selectPrompt string, connectableOnly bool, accent ui.Accent) (*sshconfig.Entry, error) {
	if alias != "" {
		e := cfg.FindByHost(alias)
		if e == nil {
			return nil, fmt.Errorf("no host named %q in %s", alias, path)
		}
		return e, nil
	}

	var items []ui.Item
	var entries []*sshconfig.Entry
	for _, e := range cfg.Entries {
		if connectableOnly && !e.Connectable() {
			continue
		}
		items = append(items, ui.Item{Label: e.Host, Sub: itemSub(e)})
		entries = append(entries, e)
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("no hosts found in %s (try `sshm add`)", path)
	}

	idx, err := ui.Select(items, selectPrompt, accent)
	if err != nil {
		return nil, err
	}
	return entries[idx], nil
}
