// Package sshconfig parses and rewrites ~/.ssh/config while preserving
// blocks it doesn't understand (Include directives, wildcard Host blocks,
// unrecognized options, formatting) byte-for-byte where possible.
package sshconfig

import (
	"os"
	"strings"
)

// Option is a single "Key Value" line inside a Host block.
// A raw passthrough line (blank line, comment, or anything we don't want
// to touch) is stored with Key == "" and Value holding the original line
// verbatim so it round-trips unchanged.
type Option struct {
	Key   string
	Value string
}

// Entry represents one "Host ..." block, plus the comment lines
// immediately above it (used as a human-readable description).
type Entry struct {
	Description string
	Host        string
	Options     []Option
}

// Config is a parsed ~/.ssh/config file.
type Config struct {
	Path     string
	Preamble []string
	Entries  []*Entry
}

// Get returns the value of the given option key (case-insensitive).
func (e *Entry) Get(key string) (string, bool) {
	for _, o := range e.Options {
		if o.Key != "" && strings.EqualFold(o.Key, key) {
			return o.Value, true
		}
	}
	return "", false
}

// Set updates the given option key, adding it if absent. Setting an empty
// value removes the option entirely.
func (e *Entry) Set(key, value string) {
	for i, o := range e.Options {
		if o.Key != "" && strings.EqualFold(o.Key, key) {
			if value == "" {
				e.Options = append(e.Options[:i], e.Options[i+1:]...)
				return
			}
			e.Options[i].Value = value
			return
		}
	}
	if value == "" {
		return
	}
	e.Options = append(e.Options, Option{Key: key, Value: value})
}

// Connectable reports whether Host is made up entirely of literal
// (non-wildcard) names, i.e. something `ssh` can actually target. A Host
// line naming several aliases for the same block (e.g. "Host github
// github.com") is connectable; PrimaryHost picks which one to use.
func (e *Entry) Connectable() bool {
	tokens := strings.Fields(e.Host)
	if len(tokens) == 0 {
		return false
	}
	for _, t := range tokens {
		if strings.ContainsAny(t, "*?") {
			return false
		}
	}
	return true
}

// PrimaryHost returns the first alias in Host, which is what `connect`
// passes to `ssh` when a block names more than one.
func (e *Entry) PrimaryHost() string {
	tokens := strings.Fields(e.Host)
	if len(tokens) == 0 {
		return e.Host
	}
	return tokens[0]
}

func isBlank(o Option) bool {
	return o.Key == "" && strings.TrimSpace(o.Value) == ""
}

func trimTrailingBlankOptions(opts []Option) []Option {
	for len(opts) > 0 && isBlank(opts[len(opts)-1]) {
		opts = opts[:len(opts)-1]
	}
	return opts
}

func trimTrailingBlankLines(lines []string) []string {
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// parseOptionLine splits a line into a directive key/value pair. It
// recognizes "Key Value", "Key=Value" and "Key = Value" forms. Blank lines
// and comments are rejected (ok == false) so callers can preserve them as
// raw passthrough content.
func parseOptionLine(line string) (key, value string, ok bool) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" || strings.HasPrefix(trimmed, "#") {
		return "", "", false
	}
	i := strings.IndexFunc(trimmed, func(r rune) bool {
		return r == ' ' || r == '\t' || r == '='
	})
	if i < 0 {
		return "", "", false
	}
	key = trimmed[:i]
	rest := strings.TrimSpace(trimmed[i:])
	rest = strings.TrimPrefix(rest, "=")
	rest = strings.TrimSpace(rest)
	if key == "" || rest == "" {
		return "", "", false
	}
	return key, rest, true
}

func trimCommentLine(line string) string {
	trimmed := strings.TrimSpace(line)
	trimmed = strings.TrimPrefix(trimmed, "#")
	return strings.TrimPrefix(trimmed, " ")
}

func isCommentLine(line string) bool {
	return strings.HasPrefix(strings.TrimSpace(line), "#")
}

// tryHostBlock looks at lines starting from i for a (possibly empty) run of
// comment lines immediately followed by a "Host ..." line. If found, it
// returns the comment text and host value, plus the index right after the
// Host line. Otherwise ok is false and next == i (nothing consumed), so the
// caller can fall back to treating lines[i] as an ordinary line.
//
// This same check is used both between blocks and while scanning a block's
// body, so a comment run immediately preceding the *next* Host line is
// never mistaken for trailing content of the current block.
func tryHostBlock(lines []string, i int) (comments []string, host string, next int, ok bool) {
	n := len(lines)
	j := i
	var c []string
	for j < n && isCommentLine(lines[j]) {
		c = append(c, trimCommentLine(lines[j]))
		j++
	}
	if j < n {
		if key, val, ok2 := parseOptionLine(lines[j]); ok2 && strings.EqualFold(key, "Host") {
			return c, val, j + 1, true
		}
	}
	return nil, "", i, false
}

// Parse reads a ~/.ssh/config file's contents into a Config.
func Parse(path string, data []byte) *Config {
	lines := strings.Split(string(data), "\n")
	// A trailing "" from the final newline shouldn't become a phantom line.
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}

	cfg := &Config{Path: path}
	n := len(lines)
	i := 0
	for i < n {
		if comments, host, next, ok := tryHostBlock(lines, i); ok {
			i = next
			var options []Option
			for i < n {
				if _, _, _, ok2 := tryHostBlock(lines, i); ok2 {
					break
				}
				if k, v, ok3 := parseOptionLine(lines[i]); ok3 {
					options = append(options, Option{Key: k, Value: v})
				} else {
					options = append(options, Option{Key: "", Value: lines[i]})
				}
				i++
			}
			cfg.Entries = append(cfg.Entries, &Entry{
				Description: strings.Join(comments, "\n"),
				Host:        host,
				Options:     trimTrailingBlankOptions(options),
			})
			continue
		}

		// Not a Host block: this single line is preamble content passed
		// through untouched (comment runs that never reach a Host line are
		// preserved one line at a time by repeated iterations here).
		cfg.Preamble = append(cfg.Preamble, lines[i])
		i++
	}

	return cfg
}

// Load reads and parses the config file at path. A missing file is treated
// as an empty config so `sshm create` can be used on a fresh machine.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &Config{Path: path}, nil
		}
		return nil, err
	}
	return Parse(path, data), nil
}

// Block renders a single entry as its "# comment\nHost ...\n    Key value"
// text, without a trailing newline.
func (e *Entry) Block() string {
	var lines []string
	if e.Description != "" {
		for _, d := range strings.Split(e.Description, "\n") {
			lines = append(lines, "# "+d)
		}
	}
	lines = append(lines, "Host "+e.Host)
	for _, o := range e.Options {
		if o.Key == "" {
			lines = append(lines, o.Value)
		} else {
			lines = append(lines, "    "+o.Key+" "+o.Value)
		}
	}
	return strings.Join(lines, "\n")
}

// String renders the full config file.
func (c *Config) String() string {
	var chunks []string
	if pre := trimTrailingBlankLines(c.Preamble); len(pre) > 0 {
		chunks = append(chunks, strings.Join(pre, "\n"))
	}
	for _, e := range c.Entries {
		chunks = append(chunks, e.Block())
	}
	if len(chunks) == 0 {
		return ""
	}
	return strings.Join(chunks, "\n\n") + "\n"
}

// Save atomically writes the config back to its Path (temp file + rename)
// so a crash mid-write can't corrupt ~/.ssh/config.
func (c *Config) Save() error {
	tmp, err := os.CreateTemp(dirOf(c.Path), ".sshm-config-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)

	if _, err := tmp.WriteString(c.String()); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmpPath, 0o600); err != nil {
		return err
	}
	return os.Rename(tmpPath, c.Path)
}

func dirOf(path string) string {
	i := strings.LastIndex(path, "/")
	if i < 0 {
		return "."
	}
	return path[:i]
}

// hasAlias reports whether alias is one of host's space-separated tokens,
// so "Host github github.com" is found by either "github" or "github.com".
func hasAlias(host, alias string) bool {
	for _, t := range strings.Fields(host) {
		if t == alias {
			return true
		}
	}
	return false
}

// FindByHost returns the entry whose Host names alias (as its whole value
// or as one of several space-separated aliases), if any.
func (c *Config) FindByHost(alias string) *Entry {
	for _, e := range c.Entries {
		if hasAlias(e.Host, alias) {
			return e
		}
	}
	return nil
}

// RemoveByHost deletes the entry whose Host names alias.
// It reports whether an entry was found and removed.
func (c *Config) RemoveByHost(alias string) bool {
	for i, e := range c.Entries {
		if hasAlias(e.Host, alias) {
			c.Entries = append(c.Entries[:i], c.Entries[i+1:]...)
			return true
		}
	}
	return false
}
