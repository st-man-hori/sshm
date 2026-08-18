# sshm

A friendlier interface to `~/.ssh/config`. Lists `Host` entries (using the
comment line(s) directly above a `Host` block as its description) and lets
you connect, add, edit, and remove them interactively instead of
hand-editing the file.

```
# Personal box, always reachable
Host home
    HostName 192.168.1.10
    User deploy
```

## Install

### Homebrew (macOS/Linux, no Go toolchain needed)

```
brew install st-man-hori/tap/sshm
```

### From source

```
go install ./cmd/sshm
```

Puts the `sshm` binary in `$GOBIN` (or `$GOPATH/bin`, usually `~/go/bin`, if
`$GOBIN` isn't set) — add that to your `PATH` and you're done.

> Using asdf (or another shim-based version manager like goenv)? Run
> `asdf reshim golang` after `go install` — asdf routes commands through
> `~/.asdf/shims`, and won't pick up a newly installed binary until you
> reshim.

Or build a local binary without installing it:

```
go build -o sshm ./cmd/sshm
```

## Usage

```
sshm connect [alias]   Pick a host and ssh into it (alias: sshm c)
sshm add               Add a new host (alias: sshm a)
sshm edit [alias]      Edit a host (current values shown as defaults) (alias: sshm e)
sshm remove [alias]    Remove a host (asks for confirmation) (alias: sshm r)
```

If `[alias]` is omitted, an interactive filterable list is shown (type to
filter, arrow keys to move, Enter to select, Esc/Ctrl-C to cancel).

- `connect` only lists literal, single hosts — wildcard blocks like `Host *`
  aren't offered as connect targets, since `ssh` can't target them directly.
- `edit` shows each field's current value as a default: press Enter to keep
  it, type a new value to replace it, or type `-` to clear an optional
  field.
- `remove` prints the block being removed and requires an explicit `y`
  before touching the file (default is No).

The config path defaults to `~/.ssh/config`; override it with `SSHM_CONFIG`.

Unrecognized directives, `Include` lines, and wildcard `Host` blocks are
preserved as-is — sshm only rewrites the blocks it's asked to touch.
