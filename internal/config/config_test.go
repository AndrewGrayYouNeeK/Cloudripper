package config

import (
	"bufio"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// isolate points Load at an empty temp settings file and disables the keychain.
func isolate(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "cloudripper", "config.json")
	t.Setenv(SettingsPathEnv, path)
	t.Setenv(NoKeyringEnv, "1")
	return path
}

func TestLoadEnv(t *testing.T) {
	isolate(t)
	t.Setenv("AWS_REGION", "eu-west-1")
	t.Setenv("GCP_BILLING_TABLE", "p.d.t")
	t.Setenv("AZURE_SUBSCRIPTION_ID", "sub")
	t.Setenv("CLOUDFLARE_ACCOUNT_ID", "cfacct")
	t.Setenv("CLOUDFLARE_API_TOKEN", "cftoken")
	t.Setenv("WATCH_INTERVAL", "5m")
	t.Setenv("WATCH_THRESHOLD", "40")
	t.Setenv("CHAOS_MAX_TARGETS", "3")
	t.Setenv("DRY_RUN", "true")

	cfg := Load()
	if cfg.AWSRegion != "eu-west-1" || cfg.GCPBillingTable != "p.d.t" || cfg.AzureSubscription != "sub" {
		t.Fatalf("cfg = %+v", cfg)
	}
	if cfg.CloudflareAccountID != "cfacct" || cfg.CloudflareAPIToken != "cftoken" {
		t.Fatalf("cloudflare cfg = %+v", cfg)
	}
	if cfg.WatchInterval != 5*time.Minute || cfg.WatchThreshold != 40 || cfg.ChaosMaxTargets != 3 || !cfg.DryRun {
		t.Fatalf("cfg = %+v", cfg)
	}
	if cfg.AuditLog != "cloudripper-audit.log" {
		t.Fatalf("audit = %s", cfg.AuditLog)
	}
}

func envMap(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestLoadPrecedence(t *testing.T) {
	saved := Settings{
		AWSProfile:           "saved-profile",
		AWSRegion:            "us-west-2",
		GCPProject:           "saved-project",
		GCPBillingTable:      "saved.billing.table",
		AzureSubscription:    "saved-sub",
		AzureResourceGroup:   "saved-rg",
		CloudflareAccountID:  "saved-account",
		CloudflareTokenSaved: true,
	}
	secrets := NewMemorySecrets()
	_ = secrets.Set(SecretCloudflareToken, "keychain-token")

	// Saved values and the keychain token are used when the environment is empty.
	cfg := LoadWith(envMap(nil), saved, secrets)
	if cfg.AWSProfile != "saved-profile" || cfg.AWSRegion != "us-west-2" || cfg.GCPProject != "saved-project" ||
		cfg.GCPBillingTable != "saved.billing.table" || cfg.AzureSubscription != "saved-sub" ||
		cfg.AzureResourceGroup != "saved-rg" || cfg.CloudflareAccountID != "saved-account" ||
		cfg.CloudflareAPIToken != "keychain-token" {
		t.Fatalf("saved cfg = %+v", cfg)
	}

	// Environment variables win over saved values and the keychain.
	cfg = LoadWith(envMap(map[string]string{
		"AWS_PROFILE":           "env-profile",
		"AWS_REGION":            "eu-central-1",
		"GCP_PROJECT":           "env-project",
		"AZURE_SUBSCRIPTION_ID": "env-sub",
		"CLOUDFLARE_ACCOUNT_ID": "env-account",
		"CLOUDFLARE_API_TOKEN":  "env-token",
	}), saved, secrets)
	if cfg.AWSProfile != "env-profile" || cfg.AWSRegion != "eu-central-1" || cfg.GCPProject != "env-project" ||
		cfg.AzureSubscription != "env-sub" || cfg.CloudflareAccountID != "env-account" || cfg.CloudflareAPIToken != "env-token" {
		t.Fatalf("env cfg = %+v", cfg)
	}
	// Unset environment fields still fall back to saved values.
	if cfg.GCPBillingTable != "saved.billing.table" || cfg.AzureResourceGroup != "saved-rg" {
		t.Fatalf("fallback cfg = %+v", cfg)
	}

	// Defaults apply when neither is set.
	cfg = LoadWith(envMap(nil), Settings{}, secrets)
	if cfg.AWSRegion != "us-east-1" || cfg.GCPRegion != "us-central1" || cfg.CloudflareAPIToken != "" || cfg.AWSProfile != "" {
		t.Fatalf("default cfg = %+v", cfg)
	}
}

func TestLoadKeychainOnlyWhenSaved(t *testing.T) {
	secrets := &countingSecrets{MemorySecrets: NewMemorySecrets()}
	_ = secrets.Set(SecretCloudflareToken, "keychain-token")
	cfg := LoadWith(envMap(nil), Settings{CloudflareAccountID: "acct"}, secrets)
	if cfg.CloudflareAPIToken != "" || secrets.gets != 0 {
		t.Fatalf("keychain read without a saved token: token=%q gets=%d", cfg.CloudflareAPIToken, secrets.gets)
	}
	cfg = LoadWith(envMap(map[string]string{"CLOUDFLARE_API_TOKEN": "env"}), Settings{CloudflareTokenSaved: true}, secrets)
	if cfg.CloudflareAPIToken != "env" || secrets.gets != 0 {
		t.Fatalf("keychain read although env token is set: gets=%d", secrets.gets)
	}
}

type countingSecrets struct {
	*MemorySecrets
	gets int
}

func (c *countingSecrets) Get(key string) (string, error) {
	c.gets++
	return c.MemorySecrets.Get(key)
}

func TestLoadReadsSettingsFileAndReportsKeychainIssue(t *testing.T) {
	path := isolate(t)
	for _, k := range []string{"GCP_PROJECT", "AZURE_SUBSCRIPTION_ID", "CLOUDFLARE_ACCOUNT_ID", "CLOUDFLARE_API_TOKEN", "AWS_PROFILE", "AWS_REGION"} {
		t.Setenv(k, "")
	}
	if err := WriteSettings(path, Settings{GCPProject: "from-file", CloudflareAccountID: "acct", CloudflareTokenSaved: true}); err != nil {
		t.Fatal(err)
	}
	cfg := Load()
	if cfg.GCPProject != "from-file" || cfg.CloudflareAccountID != "acct" {
		t.Fatalf("cfg = %+v", cfg)
	}
	if cfg.CloudflareAPIToken != "" {
		t.Fatal("token must be empty when the keychain is disabled")
	}
	issues := strings.Join(LoadIssues(), "\n")
	if !strings.Contains(issues, "keychain access is disabled") {
		t.Fatalf("issues = %q", issues)
	}
}

func TestLoadBadSettingsFileFallsBackToEnv(t *testing.T) {
	path := isolate(t)
	t.Setenv("GCP_PROJECT", "env-project")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := Load()
	if cfg.GCPProject != "env-project" {
		t.Fatalf("cfg = %+v", cfg)
	}
	if len(LoadIssues()) == 0 {
		t.Fatal("expected a settings issue")
	}
}

func TestApplyAWSProfile(t *testing.T) {
	t.Setenv("AWS_PROFILE", "")
	_ = os.Unsetenv("AWS_PROFILE")
	stateMu.Lock()
	appliedProfile = ""
	stateMu.Unlock()

	applyAWSProfile("saved")
	if got := os.Getenv("AWS_PROFILE"); got != "saved" {
		t.Fatalf("AWS_PROFILE = %q", got)
	}
	applyAWSProfile("other")
	if got := os.Getenv("AWS_PROFILE"); got != "other" {
		t.Fatalf("AWS_PROFILE after change = %q", got)
	}
	applyAWSProfile("")
	if _, ok := os.LookupEnv("AWS_PROFILE"); ok {
		t.Fatal("AWS_PROFILE should be cleared when the saved profile is removed")
	}
	// A profile the user set is never replaced.
	t.Setenv("AWS_PROFILE", "user")
	applyAWSProfile("saved")
	if got := os.Getenv("AWS_PROFILE"); got != "user" {
		t.Fatalf("user AWS_PROFILE replaced with %q", got)
	}
}

func TestSettingsRoundTripAndPermissions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "config.json")
	s, err := ReadSettings(path)
	if err != nil || s != (Settings{}) {
		t.Fatalf("missing file: %+v %v", s, err)
	}
	in := Settings{GCPProject: "  p  ", CloudflareAccountID: "a", CloudflareTokenSaved: true}
	if err := WriteSettings(path, in); err != nil {
		t.Fatal(err)
	}
	out, err := ReadSettings(path)
	if err != nil {
		t.Fatal(err)
	}
	if out.GCPProject != "p" || out.CloudflareAccountID != "a" || !out.CloudflareTokenSaved {
		t.Fatalf("round trip = %+v", out)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if mode := info.Mode().Perm(); mode&0o077 != 0 && os.PathSeparator == '/' {
		t.Fatalf("settings mode = %v, want owner-only", mode)
	}
	data, _ := os.ReadFile(path)
	if strings.Contains(strings.ToLower(string(data)), "token\":\"") {
		t.Fatalf("settings file must not hold a token value: %s", data)
	}
}

func TestMemorySecrets(t *testing.T) {
	m := NewMemorySecrets()
	if _, err := m.Get("k"); !errors.Is(err, ErrSecretNotFound) {
		t.Fatalf("Get missing = %v", err)
	}
	_ = m.Set("k", "v")
	if v, _ := m.Get("k"); v != "v" {
		t.Fatalf("Get = %q", v)
	}
	if err := m.Delete("k"); err != nil {
		t.Fatal(err)
	}
	if err := m.Delete("k"); !errors.Is(err, ErrSecretNotFound) {
		t.Fatalf("Delete missing = %v", err)
	}
	if err := DefaultSecretsDisabled(t).Set("k", "v"); !errors.Is(err, ErrKeyringDisabled) {
		t.Fatalf("disabled Set = %v", err)
	}
}

func DefaultSecretsDisabled(t *testing.T) SecretStore {
	t.Setenv(NoKeyringEnv, "1")
	return DefaultSecrets()
}

func TestParseAWSProfiles(t *testing.T) {
	cfgFile := `
[default]
region = us-east-2
[profile prod]
region=eu-west-1
sso_session = corp
[sso-session corp]
sso_region = us-east-1
[services dev]
`
	creds := `
[default]
aws_access_key_id = AKIAEXAMPLEEXAMPLE00
aws_secret_access_key = not-a-real-secret
[ci]
aws_access_key_id = x
`
	a := ParseAWSProfiles(bufio.NewScanner(strings.NewReader(cfgFile)), true)
	b := ParseAWSProfiles(bufio.NewScanner(strings.NewReader(creds)), false)
	got := MergeAWSProfiles(a, b)
	want := []AWSProfileInfo{{Name: "default", Region: "us-east-2"}, {Name: "ci"}, {Name: "prod", Region: "eu-west-1"}}
	if len(got) != len(want) {
		t.Fatalf("profiles = %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("profiles = %+v, want %+v", got, want)
		}
	}
}

func TestDetectAWSProfilesHonorsEnvPaths(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config")
	credPath := filepath.Join(dir, "credentials")
	_ = os.WriteFile(cfgPath, []byte("[profile dev]\nregion = ap-south-1\n"), 0o600)
	_ = os.WriteFile(credPath, []byte("[dev]\naws_access_key_id = x\n"), 0o600)
	t.Setenv("AWS_CONFIG_FILE", cfgPath)
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", credPath)
	got := DetectAWSProfiles()
	if len(got) != 1 || got[0].Name != "dev" || got[0].Region != "ap-south-1" {
		t.Fatalf("profiles = %+v", got)
	}
}
