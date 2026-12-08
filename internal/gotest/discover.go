package gotest

import (
	"bytes"
	"context"
	"strings"

	"github.com/emrelab/go-flake-hunter/internal/domain"
	"github.com/emrelab/go-flake-hunter/internal/policy"
)

// Discover lists test functions in source order.
//
// `go test -list '.*'` prints them in file/declaration order, which is exactly
// the baseline order the order probe needs (verified on Go 1.26.2:
// -run alternatives do NOT reorder execution, so this is the only source of
// truth for "what order would the package run in by default").
func (e *Exec) Discover(ctx context.Context, pkgDir string) ([]domain.TestID, error) {
	ctx, release, lerr := policy.Locked(ctx, pkgDir)
	if lerr != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, domain.Wrap(domain.ErrInternal, "could not acquire lock: %v", lerr)
	}
	defer release()

	cmd := commandContext(ctx, e.goBin(), "test", "-list", ".*", ".")
	cmd.Dir = pkgDir

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		// A TestMain that exits before printing the list still lets the binary
		// report what happened; a build failure never runs the binary at all.
		// The two are different verdicts (exit 7 "package failed" vs exit 6
		// "does not build"), and conflating them sends the reader hunting for
		// a compiler error that does not exist.
		if strings.Contains(stdout.String(), "[setup failed]") || strings.Contains(stderr.String(), "[setup failed]") {
			detail := strings.TrimSpace(stderr.String())
			if detail == "" {
				detail = strings.TrimSpace(stdout.String())
			}
			return nil, domain.Wrap(domain.ErrPackageFailed, "%s failed before listing its tests: %s",
				pkgDir, firstLines(detail, 3))
		}
		// A TestMain that exits non-zero even for -test.list still lets the
		// binary print the list first (measured: a successful suite with a
		// non-zero TestMain exited 7/1 and the package was reported as a build
		// failure). Build failures print diagnostics and no test names, so the
		// list itself is the discriminator.
		if !strings.Contains(stdout.String(), "Test") {
			detail := strings.TrimSpace(stderr.String())
			if detail == "" {
				detail = strings.TrimSpace(stdout.String())
			}
			if detail == "" {
				detail = err.Error()
			}
			return nil, domain.Wrap(domain.ErrBuildFailed, "%s could not be listed: %s",
				pkgDir, firstLines(detail, 3))
		}
	}

	importPath, err := e.importPath(ctx, pkgDir)
	if err != nil {
		return nil, err
	}

	var tests []domain.TestID
	for _, line := range strings.Split(stdout.String(), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || !strings.HasPrefix(line, "Test") {
			continue // "ok pkg 0.1s", "? pkg [no test files]", blank
		}
		if strings.ContainsAny(line, " \t") {
			continue // "ok  \tpkg\t0.1s" and friends
		}
		tests = append(tests, domain.TestID{Package: importPath, Name: line})
	}
	return tests, nil
}

// importPath resolves the module import path for a directory, so TestID carries
// a stable identity (":" in a capsule must not depend on the caller's cwd).
func (e *Exec) importPath(ctx context.Context, pkgDir string) (string, error) {
	cmd := commandContext(ctx, e.goBin(), "list", "-f", "{{.ImportPath}}", ".")
	cmd.Dir = pkgDir
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if err != nil {
		return "", domain.Wrap(domain.ErrBuildFailed, "%s import path could not be resolved", pkgDir)
	}
	return strings.TrimSpace(string(out)), nil
}
