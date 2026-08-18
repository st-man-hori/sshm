// Command sshm is a small wrapper around ~/.ssh/config: it lists Host
// entries (using the comment lines above each Host as a description) and
// lets you connect, add, edit, and remove them interactively.
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"

	"github.com/spf13/cobra"

	"sshm/internal/ui"
)

// version is set via -ldflags at release build time (see .goreleaser.yaml);
// it stays "dev" for local `go build`/`go run`.
var version = "dev"

var rootCmd = &cobra.Command{
	Use:   "sshm",
	Short: "A friendlier interface to ~/.ssh/config",
	Long: `sshm lists Host entries from ~/.ssh/config — using the comment
line(s) directly above a Host block as its description — and lets
you connect, add, edit, and remove them interactively instead of
hand-editing the file.

Config file: $SSHM_CONFIG, or ~/.ssh/config if unset.`,
	Version:       version,
	SilenceUsage:  true,
	SilenceErrors: true,
}

func main() {
	rootCmd.AddCommand(connectCmd, addCmd, editCmd, removeCmd)
	if err := rootCmd.Execute(); err != nil {
		handleErr(err)
	}
}

func handleErr(err error) {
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
