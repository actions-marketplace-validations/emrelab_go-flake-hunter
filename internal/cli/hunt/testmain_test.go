package clihunt_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/emrelab/go-flake-hunter/internal/clitest"
	"github.com/emrelab/go-flake-hunter/internal/domain"
)

// A TestMain that dies before listing tests is a PACKAGE failure, not a build
// failure: the package compiles (go build succeeds) and the test binary runs —
// it just never reaches m.Run. The reference binds exit 6 to "does not build"
// and exit 7 to "a package failed independently of its tests", so reporting the
// build error sent the reader looking for a compiler problem that is not there.
func TestHuntReportsTestMainFailureAsPackageFailure(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: runs real go test")
	}
	dir := shortPkg(t, map[string]string{"main_test.go": `package audit

import (
	"fmt"
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	fmt.Println("[setup failed] deliberate")
	os.Exit(1)
}

func TestX(t *testing.T) {}
`})
	code, out, errOut := clitest.Run("hunt", dir, "-capsule-dir", filepath.Join(t.TempDir(), "capsules"))
	if code != domain.ExitPackageFailed {
		t.Fatalf("code = %d, want %d (exit 6 says the package does not compile, and it does)\nstdout: %s\nstderr: %s",
			code, domain.ExitPackageFailed, out, errOut)
	}
	if !strings.Contains(errOut, "package failed") {
		t.Errorf("stderr does not name a package failure: %q", errOut)
	}
	if strings.Contains(errOut, "build") {
		t.Errorf("stderr still blames the build: %q", errOut)
	}
}

// One sick package must not hide the rest of the checkout: exit 7 is a
// per-package verdict and the scan continues.
func TestHuntKeepsScanningAfterATestMainFailure(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: runs real go test")
	}
	root := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module audit.local/mixed\n\ngo 1.26\n")
	write("bad/main_test.go", `package bad

import (
	"fmt"
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	fmt.Println("[setup failed] deliberate")
	os.Exit(1)
}
`)
	write("good/good_test.go", `package good

import "testing"

func TestFine(t *testing.T) {}
`)
	// Run from the fixture root, the way a user would: `./...` is resolved
	// against the process working directory, and `go list` only accepts a
	// pattern inside the module it is invoked in.
	t.Chdir(root)
	code, out, errOut := clitest.Run("hunt", "./...", "-v", "-capsule-dir", filepath.Join(t.TempDir(), "capsules"))
	if code != domain.ExitPackageFailed {
		t.Fatalf("code = %d, want %d\nstdout: %s\nstderr: %s", code, domain.ExitPackageFailed, out, errOut)
	}
	if !strings.Contains(errOut, "bad") {
		t.Errorf("the failed package is not named: %q", errOut)
	}
	// The healthy package was still scanned: its test reached a verdict.
	if !strings.Contains(out, "good:TestFine") {
		t.Errorf("the healthy package was not scanned:\nstdout: %s\nstderr: %s", out, errOut)
	}
}
