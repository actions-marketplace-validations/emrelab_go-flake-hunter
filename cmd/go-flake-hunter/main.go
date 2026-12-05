// Command go-flake-hunter reproduces flakes in Go tests and generates a
// regression test that can be committed to the repository.
package main

import (
	"context"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"

	"github.com/emrelab/go-flake-hunter/internal/cli"
)

// version is filled at build time via -ldflags "-X main.version=0.1.0".
var version = "dev"

// moduleVersion is the version Go recorded for the main module. A plain build
// inside the module writes "(devel)"; `go install pkg@vX` writes the resolved
// version, and that is the only place it exists — the install path cannot pass
// -ldflags, so the linker stamp stays at its default there.
func moduleVersion() string {
	bi, ok := debug.ReadBuildInfo()
	if !ok || bi == nil {
		return ""
	}
	return bi.Main.Version
}

func main() {
	// One value feeds the version command, the SARIF driver name and every
	// capsule's tool.version, so a `go install` build identifies itself
	// everywhere it writes evidence.
	version = cli.ResolveVersion(version, moduleVersion())
	cli.Version = version

	// Ctrl-C / SIGTERM: forwarded to running go test subprocesses and to
	// temporary harness cleanup. main only sets up the context here.
	ctx, stop := signal.NotifyContext(context.Background(),
		os.Interrupt, syscall.SIGTERM)
	defer stop()

	os.Exit(cli.Execute(ctx, os.Args[1:], cli.IO{
		Stdout: os.Stdout,
		Stderr: os.Stderr,
	}))
}
