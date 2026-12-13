package config

import (
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Config holds runtime settings for Cloudripper.
type Config struct {
	AWSProfile          string
	AWSRegion           string
	AllRegions          bool
	GCPProject          string
	GCPRegion           string
	GCPBillingTable     string
	AzureSubscription   string
	AzureResourceGroup  string
	CloudflareAccountID string
	CloudflareAPIToken  string
	ChaosEndpoint       string
	ChaosProvider       string
	ChaosAPIKey         string
	DryRun              bool
	AuditLog            string
	SlackWebhook        string
	SMTPHost            string
	SMTPPort            int
	SMTPUser            string
	SMTPPassword        string
	AlertEmailFrom      string
	AlertEmailTo        string
	WatchInterval       time.Duration
	WatchThreshold      float64
	ChaosMaxDuration    time.Duration
	ChaosMaxTargets     int
}

// Load reads configuration. Environment variables win; otherwise values come
// from the settings file the desktop Connect screen saves (see SettingsPath),
// and the Cloudflare API token from the OS keychain when one was saved there.
// A missing or unreadable settings file or keychain falls back to the
// environment alone; see LoadIssues for the reason.
//
// The AWS SDK reads its profile from AWS_PROFILE, so when AWS_PROFILE is unset
// and a profile is saved, Load exports the saved profile to this process.
func Load() Config {
	var issues []string
	settings := Settings{}
	if path, err := SettingsPath(); err != nil {
		issues = append(issues, err.Error())
	} else if s, err := ReadSettings(path); err != nil {
		issues = append(issues, err.Error())
	} else {
		settings = s
	}
	cfg := loadFrom(os.Getenv, settings, DefaultSecrets(), &issues)
	setLoadIssues(issues)
	applyAWSProfile(cfg.AWSProfile)
	return cfg
}

// LoadWith builds a Config from an environment lookup, saved settings, and a
// secret store, using the same precedence as Load. It has no side effects.
func LoadWith(getenv func(string) string, settings Settings, secrets SecretStore) Config {
	return loadFrom(getenv, settings, secrets, nil)
}

func loadFrom(getenv func(string) string, s Settings, secrets SecretStore, issues *[]string) Config {
	pick := func(key, saved, fallback string) string {
		if v := strings.TrimSpace(getenv(key)); v != "" {
			return v
		}
		if saved != "" {
			return saved
		}
		return fallback
	}
	token := strings.TrimSpace(getenv("CLOUDFLARE_API_TOKEN"))
	if token == "" && s.CloudflareTokenSaved && secrets != nil {
		v, err := secrets.Get(SecretCloudflareToken)
		switch {
		case err == nil:
			token = strings.TrimSpace(v)
			rememberSecret(token)
		case issues != nil:
			*issues = append(*issues, "Cloudflare API token: "+err.Error())
		}
	}
	return Config{
		AWSProfile:          pick("AWS_PROFILE", s.AWSProfile, ""),
		AWSRegion:           pick("AWS_REGION", s.AWSRegion, "us-east-1"),
		GCPProject:          pick("GCP_PROJECT", s.GCPProject, ""),
		GCPRegion:           pick("GCP_REGION", s.GCPRegion, "us-central1"),
		GCPBillingTable:     pick("GCP_BILLING_TABLE", s.GCPBillingTable, ""),
		AzureSubscription:   pick("AZURE_SUBSCRIPTION_ID", s.AzureSubscription, ""),
		AzureResourceGroup:  pick("AZURE_RESOURCE_GROUP", s.AzureResourceGroup, ""),
		CloudflareAccountID: pick("CLOUDFLARE_ACCOUNT_ID", s.CloudflareAccountID, ""),
		CloudflareAPIToken:  token,
		ChaosEndpoint:       getenv("CHAOS_ENDPOINT"),
		ChaosProvider:       envOrWith(getenv, "CHAOS_PROVIDER", "chaos-mesh"),
		ChaosAPIKey:         getenv("CHAOS_API_KEY"),
		DryRun:              getenv("DRY_RUN") == "true",
		AuditLog:            envOrWith(getenv, "CLOUDRIPPER_AUDIT_LOG", "cloudripper-audit.log"),
		SlackWebhook:        getenv("SLACK_WEBHOOK_URL"),
		SMTPHost:            getenv("SMTP_HOST"),
		SMTPPort:            envInt(getenv, "SMTP_PORT", 587),
		SMTPUser:            getenv("SMTP_USER"),
		SMTPPassword:        getenv("SMTP_PASSWORD"),
		AlertEmailFrom:      getenv("ALERT_EMAIL_FROM"),
		AlertEmailTo:        getenv("ALERT_EMAIL_TO"),
		WatchInterval:       envDuration(getenv, "WATCH_INTERVAL", 15*time.Minute),
		WatchThreshold:      envFloat(getenv, "WATCH_THRESHOLD", 0.25),
		ChaosMaxDuration:    envDuration(getenv, "CHAOS_MAX_DURATION", 5*time.Minute),
		ChaosMaxTargets:     envInt(getenv, "CHAOS_MAX_TARGETS", 20),
	}
}

var (
	stateMu        sync.Mutex
	lastIssues     []string
	appliedProfile string
)

func setLoadIssues(issues []string) {
	stateMu.Lock()
	lastIssues = append([]string(nil), issues...)
	stateMu.Unlock()
}

// LoadIssues returns why the last Load could not use the settings file or
// keychain. Messages never contain secret values.
func LoadIssues() []string {
	stateMu.Lock()
	defer stateMu.Unlock()
	return append([]string(nil), lastIssues...)
}

// applyAWSProfile exports a saved profile as AWS_PROFILE. A profile the user
// set in the environment is left alone. A profile this process exported
// earlier is updated or cleared when the saved one changes.
func applyAWSProfile(profile string) {
	stateMu.Lock()
	defer stateMu.Unlock()
	current := os.Getenv("AWS_PROFILE")
	if current != "" && current != appliedProfile {
		return
	}
	if profile == current {
		return
	}
	if profile == "" {
		_ = os.Unsetenv("AWS_PROFILE")
	} else {
		_ = os.Setenv("AWS_PROFILE", profile)
	}
	appliedProfile = profile
}

func envOrWith(getenv func(string) string, key, fallback string) string {
	if v := getenv(key); v != "" {
		return v
	}
	return fallback
}

func envInt(getenv func(string) string, key string, fallback int) int {
	v := getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

func envFloat(getenv func(string) string, key string, fallback float64) float64 {
	v := getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return fallback
	}
	return n
}

func envDuration(getenv func(string) string, key string, fallback time.Duration) time.Duration {
	v := getenv(key)
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return fallback
	}
	return d
}
