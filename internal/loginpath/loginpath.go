// Package loginpath gives a GUI app the PATH a terminal would have.
//
// A macOS app opened from Finder or the Dock starts with a minimal PATH
// (/usr/bin:/bin:/usr/sbin:/sbin) and does not read ~/.zprofile or ~/.zshrc.
// Some cloud credential chains run a command-line tool: Azure's default
// credential runs `az` (Azure CLI) and `azd`, and an AWS profile may use
// credential_process. Without the login PATH those tools are not found.
package loginpath

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const marker = "__CLOUDRIPPER_PATH__"

// Fallbacks are common install locations added when the login shell
// cannot be read (Homebrew on Apple silicon and Intel).
var Fallbacks = []string{"/opt/homebrew/bin", "/opt/homebrew/sbin", "/usr/local/bin"}

// Fix merges the login shell PATH into this process's PATH on macOS.
// It does nothing on other systems. It returns the PATH it set, or "".
func Fix(ctx context.Context) string {
	if runtime.GOOS != "darwin" {
		return ""
	}
	shell := strings.TrimSpace(os.Getenv("SHELL"))
	if shell == "" {
		shell = "/bin/zsh"
	}
	login, _ := FromShell(ctx, shell, 5*time.Second)
	merged := Merge(os.Getenv("PATH"), login, Fallbacks)
	if merged != os.Getenv("PATH") {
		_ = os.Setenv("PATH", merged)
	}
	return merged
}

// FromShell runs shell as an interactive login shell and returns its PATH.
func FromShell(ctx context.Context, shell string, timeout time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	// -i -l loads ~/.zprofile and ~/.zshrc (or the bash equivalents).
	cmd := exec.CommandContext(ctx, shell, "-i", "-l", "-c", "printf '"+marker+"%s"+marker+"' \"$PATH\"")
	cmd.Stdin = nil
	cmd.Env = append(os.Environ(), "CLOUDRIPPER_LOGINPATH=1")
	out, err := cmd.Output()
	if err != nil && len(out) == 0 {
		return "", err
	}
	return Extract(string(out)), nil
}

// Extract returns the PATH between the markers, ignoring anything shell
// startup files print.
func Extract(output string) string {
	start := strings.Index(output, marker)
	if start < 0 {
		return ""
	}
	rest := output[start+len(marker):]
	end := strings.Index(rest, marker)
	if end < 0 {
		return ""
	}
	return strings.TrimSpace(rest[:end])
}

// Merge returns current followed by entries from login and then fallbacks
// that are not already present. Order within each list is kept; empty and
// relative entries from login and fallbacks are dropped.
func Merge(current, login string, fallbacks []string) string {
	sep := string(os.PathListSeparator)
	seen := map[string]bool{}
	var out []string
	add := func(entry string, requireAbs bool) {
		entry = strings.TrimSpace(entry)
		if entry == "" || seen[entry] {
			return
		}
		if requireAbs && !filepath.IsAbs(entry) {
			return
		}
		seen[entry] = true
		out = append(out, entry)
	}
	for _, e := range strings.Split(current, sep) {
		add(e, false)
	}
	for _, e := range strings.Split(login, sep) {
		add(e, true)
	}
	for _, e := range fallbacks {
		add(e, true)
	}
	return strings.Join(out, sep)
}
