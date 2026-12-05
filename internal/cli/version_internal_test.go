package cli

import "testing"

// The version command, the SARIF driver and every capsule's tool.version read
// one value: cli.Version. `go install pkg@vX` cannot pass -ldflags, so the
// linker stamp stays "dev" and the module version Go records is the only
// available source (measured on v0.5.0: `go-flake-hunter version` printed
// "dev" while go.mod said v0.5.0).
func TestResolveVersion(t *testing.T) {
	for _, tc := range []struct {
		name, stamped, module, want string
	}{
		{"linker stamp wins", "0.5.0", "v0.9.9", "0.5.0"},
		{"linker stamp wins over devel", "0.5.0", "(devel)", "0.5.0"},
		{"module version", "dev", "v0.5.0", "0.5.0"},
		{"module pre-release", "dev", "v0.5.1-rc.1", "0.5.1-rc.1"},
		{"module pseudo-version", "dev", "v0.5.1-0.20261205081950-d9e1a6c6ac7d", "0.5.1-0.20261205081950-d9e1a6c6ac7d"},
		{"module version without v", "dev", "0.5.0", "0.5.0"},
		{"local development", "dev", "(devel)", "dev"},
		{"missing build info", "dev", "", "dev"},
		{"empty stamp falls back to the module", "", "v0.5.0", "0.5.0"},
		{"empty stamp and no build info", "", "", "dev"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := ResolveVersion(tc.stamped, tc.module); got != tc.want {
				t.Fatalf("ResolveVersion(%q, %q) = %q, want %q", tc.stamped, tc.module, got, tc.want)
			}
		})
	}
}
