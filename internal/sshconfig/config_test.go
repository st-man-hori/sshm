package sshconfig

import (
	"strings"
	"testing"
)

const sample = `Include ~/.ssh/config.d/*

# Personal box, always reachable
Host home
    HostName 192.0.2.10
    User testuser
    Port 22022
    IdentityFile ~/.ssh/id_home

# Work bastion
# second comment line
Host work-bastion
    HostName bastion.example.com
    User bastion-user
    ForwardAgent yes

Host *
    ServerAliveInterval 60
`

func TestParseExtractsDescriptionsAndOptions(t *testing.T) {
	cfg := Parse("test", []byte(sample))

	if len(cfg.Entries) != 3 {
		t.Fatalf("expected 3 entries, got %d", len(cfg.Entries))
	}

	home := cfg.Entries[0]
	if home.Host != "home" {
		t.Errorf("host = %q, want home", home.Host)
	}
	if home.Description != "Personal box, always reachable" {
		t.Errorf("description = %q", home.Description)
	}
	if v, _ := home.Get("HostName"); v != "192.0.2.10" {
		t.Errorf("HostName = %q", v)
	}
	if v, _ := home.Get("Port"); v != "22022" {
		t.Errorf("Port = %q", v)
	}
	if !home.Connectable() {
		t.Errorf("home should be connectable")
	}

	work := cfg.Entries[1]
	if work.Description != "Work bastion\nsecond comment line" {
		t.Errorf("description = %q", work.Description)
	}

	wildcard := cfg.Entries[2]
	if wildcard.Connectable() {
		t.Errorf("Host * should not be connectable")
	}

	if !strings.Contains(strings.Join(cfg.Preamble, "\n"), "Include") {
		t.Errorf("preamble should retain Include line, got %q", cfg.Preamble)
	}
}

func TestSetAndBlockRoundTrip(t *testing.T) {
	cfg := Parse("test", []byte(sample))
	home := cfg.Entries[0]
	home.Set("User", "renamed")
	home.Set("Port", "") // remove

	block := home.Block()
	if !strings.Contains(block, "User renamed") {
		t.Errorf("block missing updated user: %q", block)
	}
	if strings.Contains(block, "Port") {
		t.Errorf("block should not contain removed Port option: %q", block)
	}
}

func TestStringRoundTripIsReparsable(t *testing.T) {
	cfg := Parse("test", []byte(sample))
	out := cfg.String()

	reparsed := Parse("test", []byte(out))
	if len(reparsed.Entries) != len(cfg.Entries) {
		t.Fatalf("reparsed entry count = %d, want %d", len(reparsed.Entries), len(cfg.Entries))
	}
	for i, e := range cfg.Entries {
		if reparsed.Entries[i].Host != e.Host {
			t.Errorf("entry %d host = %q, want %q", i, reparsed.Entries[i].Host, e.Host)
		}
		if reparsed.Entries[i].Description != e.Description {
			t.Errorf("entry %d description = %q, want %q", i, reparsed.Entries[i].Description, e.Description)
		}
	}
}

func TestAddAndRemoveEntry(t *testing.T) {
	cfg := Parse("test", []byte(sample))
	cfg.Entries = append(cfg.Entries, &Entry{
		Description: "New box",
		Host:        "newbox",
		Options: []Option{
			{Key: "HostName", Value: "198.51.100.5"},
		},
	})
	if cfg.FindByHost("newbox") == nil {
		t.Fatalf("expected to find newbox")
	}

	if !cfg.RemoveByHost("work-bastion") {
		t.Fatalf("expected removal to succeed")
	}
	if cfg.FindByHost("work-bastion") != nil {
		t.Errorf("work-bastion should be gone")
	}
	if len(cfg.Entries) != 3 {
		t.Errorf("expected 3 entries after add+remove, got %d", len(cfg.Entries))
	}
}

func TestMultiAliasHostIsConnectable(t *testing.T) {
	cfg := Parse("test", []byte("Host github github.com\n    HostName github.com\n    User git\n"))
	if len(cfg.Entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(cfg.Entries))
	}

	e := cfg.Entries[0]
	if !e.Connectable() {
		t.Errorf("multi-alias host without wildcards should be connectable")
	}
	if got := e.PrimaryHost(); got != "github" {
		t.Errorf("PrimaryHost() = %q, want github", got)
	}

	for _, alias := range []string{"github", "github.com"} {
		if cfg.FindByHost(alias) != e {
			t.Errorf("FindByHost(%q) did not find the multi-alias entry", alias)
		}
	}

	wildcard := Parse("test", []byte("Host * bar\n    ForwardAgent yes\n")).Entries[0]
	if wildcard.Connectable() {
		t.Errorf("a Host line with any wildcard token should not be connectable")
	}
}

func TestLoadMissingFileReturnsEmptyConfig(t *testing.T) {
	cfg, err := Load("/nonexistent/path/does/not/exist/config")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cfg.Entries) != 0 {
		t.Errorf("expected empty config")
	}
}
