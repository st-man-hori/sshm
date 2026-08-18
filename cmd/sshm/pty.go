package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"

	"github.com/creack/pty"
	"golang.org/x/term"
)

var spinnerFrames = []rune{'⠋', '⠙', '⠹', '⠸', '⠼', '⠴', '⠦', '⠧', '⠇', '⠏'}

// runInteractive runs c through a pty, showing a spinner on stderr until the
// child produces its first byte of output. ssh doesn't write anything while
// it's still resolving/connecting, so without this the terminal just looks
// frozen between hitting Enter on a host and the remote banner/prompt
// showing up. A pty (rather than a plain pipe) keeps ssh's own interactive
// behavior intact: password prompts, host key confirmation, color, and
// window resizing all work exactly as they would running ssh directly.
func runInteractive(c *exec.Cmd, label string) error {
	ptmx, err := pty.Start(c)
	if err != nil {
		return err
	}
	defer ptmx.Close()

	stdinFd := int(os.Stdin.Fd())
	oldState, err := term.MakeRaw(stdinFd)
	if err != nil {
		return err
	}
	defer term.Restore(stdinFd, oldState)

	resize := func() { _ = pty.InheritSize(os.Stdin, ptmx) }
	resize()
	winch := make(chan os.Signal, 1)
	signal.Notify(winch, syscall.SIGWINCH)
	defer signal.Stop(winch)
	go func() {
		for range winch {
			resize()
		}
	}()

	go io.Copy(ptmx, os.Stdin)

	stop := make(chan struct{})
	stopped := make(chan struct{})
	go spin(label, stop, stopped)
	spinning := true
	stopSpinner := func() {
		if spinning {
			close(stop)
			<-stopped
			spinning = false
		}
	}

	buf := make([]byte, 4096)
	for {
		n, rerr := ptmx.Read(buf)
		if n > 0 {
			stopSpinner()
			os.Stdout.Write(buf[:n])
		}
		if rerr != nil {
			stopSpinner()
			break
		}
	}

	return c.Wait()
}

func spin(label string, stop <-chan struct{}, stopped chan<- struct{}) {
	ticker := time.NewTicker(90 * time.Millisecond)
	defer ticker.Stop()
	i := 0
	fmt.Fprintf(os.Stderr, "\r%c %s", spinnerFrames[0], label)
	for {
		select {
		case <-stop:
			fmt.Fprint(os.Stderr, "\r\x1b[K")
			close(stopped)
			return
		case <-ticker.C:
			i++
			fmt.Fprintf(os.Stderr, "\r%c %s", spinnerFrames[i%len(spinnerFrames)], label)
		}
	}
}
