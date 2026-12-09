//go:build windows

package cli

import "testing"

// The separator rule is only observable on Windows: there a relative path is
// spelled with backslashes and filepath.ToSlash rewrites it, while on Unix a
// backslash is a legal filename character and ToSlash is identity. On Unix this
// test would prove nothing, which is why it carries the build tag.
//
// The absolute case is the one the Windows CI job caught: rewriting
// `C:\work\repo` to `C:/work/repo` buys no portability (that path is this
// machine's), and it broke the invariant that a capsule's reproduce command
// names exactly the path the store wrote.
func TestPortableSlashSeparatorRule(t *testing.T) {
	abs := `C:\work\repo\pkg`
	if got := portableSlash(abs); got != abs {
		t.Errorf("absolute path rewritten: %q -> %q", abs, got)
	}
	if got := portableSlash(`sub\pkg`); got != "sub/pkg" {
		t.Errorf("relative path not normalized: %q -> %q", `sub\pkg`, got)
	}
	if got := portableSlash(`.`); got != "." {
		t.Errorf("bare dot changed: %q", got)
	}
}
