package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Settings is the non-secret configuration saved by the desktop Connect
// screen. The CLI reads the same file. Environment variables override every
// field. Secrets such as the Cloudflare API token are never written here;
// they live in the operating system keychain (see SecretStore).
type Settings struct {
	AWSProfile          string `json:"aws_profile,omitempty"`
	AWSRegion           string `json:"aws_region,omitempty"`
	GCPProject          string `json:"gcp_project,omitempty"`
	GCPRegion           string `json:"gcp_region,omitempty"`
	GCPBillingTable     string `json:"gcp_billing_table,omitempty"`
	AzureSubscription   string `json:"azure_subscription_id,omitempty"`
	AzureResourceGroup  string `json:"azure_resource_group,omitempty"`
	CloudflareAccountID string `json:"cloudflare_account_id,omitempty"`
	// CloudflareTokenSaved records that a Cloudflare API token was saved in
	// the keychain, so the keychain is only read when there is something to read.
	CloudflareTokenSaved bool `json:"cloudflare_token_in_keychain,omitempty"`
}

// SettingsPathEnv overrides the settings file location.
const SettingsPathEnv = "CLOUDRIPPER_CONFIG"

// SettingsPath returns the settings file path: $CLOUDRIPPER_CONFIG when set,
// otherwise <user config dir>/cloudripper/config.json
// (~/Library/Application Support on macOS, %AppData% on Windows,
// $XDG_CONFIG_HOME or ~/.config on Linux).
func SettingsPath() (string, error) {
	if p := strings.TrimSpace(os.Getenv(SettingsPathEnv)); p != "" {
		return p, nil
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("find user config dir: %w", err)
	}
	return filepath.Join(base, "cloudripper", "config.json"), nil
}

// ReadSettings reads the settings file. A missing file is not an error.
func ReadSettings(path string) (Settings, error) {
	var s Settings
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	if len(strings.TrimSpace(string(data))) == 0 {
		return s, nil
	}
	if err := json.Unmarshal(data, &s); err != nil {
		return Settings{}, fmt.Errorf("read %s: %w", path, err)
	}
	return s.trimmed(), nil
}

// WriteSettings saves the settings file with owner-only permissions.
// The write goes through a temporary file and a rename.
func WriteSettings(path string, s Settings) error {
	s = s.trimmed()
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".config-*.json")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}

func (s Settings) trimmed() Settings {
	s.AWSProfile = strings.TrimSpace(s.AWSProfile)
	s.AWSRegion = strings.TrimSpace(s.AWSRegion)
	s.GCPProject = strings.TrimSpace(s.GCPProject)
	s.GCPRegion = strings.TrimSpace(s.GCPRegion)
	s.GCPBillingTable = strings.TrimSpace(s.GCPBillingTable)
	s.AzureSubscription = strings.TrimSpace(s.AzureSubscription)
	s.AzureResourceGroup = strings.TrimSpace(s.AzureResourceGroup)
	s.CloudflareAccountID = strings.TrimSpace(s.CloudflareAccountID)
	return s
}
