package loginpath

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestExtract(t *testing.T) {
	out := "Welcome!\n" + marker + "/opt/homebrew/bin:/usr/bin" + marker + "bye"
	if got := Extract(out); got != "/opt/homebrew/bin:/usr/bin" {
		t.Fatalf("Extract = %q", got)
	}
	if got := Extract("no markers"); got != "" {
		t.Fatalf("Extract without markers = %q", got)
	}
	if got := Extract(marker + "unterminated"); got != "" {
		t.Fatalf("Extract unterminated = %q", got)
	}
}

func TestMerge(t *testing.T) {
	sep := string(os.PathListSeparator)
	current := strings.Join([]string{"/usr/bin", "/bin"}, sep)
	login := strings.Join([]string{"/opt/homebrew/bin", "/usr/bin", "relative/bin", ""}, sep)
	got := Merge(current, login, []string{"/usr/local/bin", "/opt/homebrew/bin"})
	want := strings.Join([]string{"/usr/bin", "/bin", "/opt/homebrew/bin", "/usr/local/bin"}, sep)
	if got != want {
		t.Fatalf("Merge = %q, want %q", got, want)
	}
	if got := Merge("", "", nil); got != "" {
		t.Fatalf("empty Merge = %q", got)
	}
}

func TestFromShell(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh")
	}
	got, err := FromShell(context.Background(), sh, 5*time.Second)
	if err != nil {
		t.Skipf("sh -i -l unavailable here: %v", err)
	}
	if got == "" {
		t.Fatal("FromShell returned an empty PATH")
	}
}
