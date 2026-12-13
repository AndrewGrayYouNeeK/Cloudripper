package runtime

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/AndrewGrayYouNeeK/Cloudripper/internal/cloud"
	"github.com/AndrewGrayYouNeeK/Cloudripper/internal/config"
)

// Provider ids used by the Connect screen.
const (
	ProviderAWS        = "aws"
	ProviderGCP        = "gcp"
	ProviderAzure      = "azure"
	ProviderCloudflare = "cloudflare"
)

// ConnectForm is what the Connect screen sends for one provider.
// CloudflareAPIToken is write-only: it is saved to the OS keychain and is
// never returned. An empty token keeps the saved one.
type ConnectForm struct {
	AWSProfile          string `json:"aws_profile"`
	AWSRegion           string `json:"aws_region"`
	GCPProject          string `json:"gcp_project"`
	GCPBillingTable     string `json:"gcp_billing_table"`
	AzureSubscription   string `json:"azure_subscription_id"`
	AzureResourceGroup  string `json:"azure_resource_group"`
	CloudflareAccountID string `json:"cloudflare_account_id"`
	CloudflareAPIToken  string `json:"cloudflare_api_token"`
}

// ConnectProvider is one provider card on the Connect screen. It never
// holds a token, key, or password.
type ConnectProvider struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Connected bool   `json:"connected"`
	// Source is "saved", "environment", "detected" (AWS shared files), or "".
	Source string `json:"source"`
	// Summary is a short, non-secret description such as "account 1234…".
	Summary string `json:"summary"`
	// EnvOverrides lists environment variables that override saved values.
	EnvOverrides []string `json:"env_overrides"`
	// Saved holds the saved non-secret values, for filling in the form.
	Saved ConnectForm `json:"saved"`
	// TokenSaved is true when a Cloudflare API token is in the keychain.
	TokenSaved bool `json:"token_saved"`
}

// ConnectState is everything the Connect screen shows.
type ConnectState struct {
	Providers    []ConnectProvider       `json:"providers"`
	AnyConnected bool                    `json:"any_connected"`
	SettingsPath string                  `json:"settings_path"`
	AWSProfiles  []config.AWSProfileInfo `json:"aws_profiles"`
	Issues       []string                `json:"issues"`
}

// TestResult is the outcome of a read-only connection test.
type TestResult struct {
	Provider  string `json:"provider"`
	OK        bool   `json:"ok"`
	Message   string `json:"message"`
	Resources int    `json:"resources"`
}

// Connector saves and tests provider settings. Fields are injectable for tests.
type Connector struct {
	SettingsPath string
	Secrets      config.SecretStore
	Getenv       func(string) string
	AWSProfiles  func() []config.AWSProfileInfo
	// Scan runs one provider's read-only inventory. Nil uses the real SDKs.
	Scan func(ctx context.Context, provider string, cfg config.Config) (int, error)
	// Timeout bounds a connection test. Zero means 60 seconds.
	Timeout time.Duration
}

// DefaultConnector uses the real settings file, OS keychain, and environment.
func DefaultConnector() (*Connector, error) {
	path, err := config.SettingsPath()
	if err != nil {
		return nil, err
	}
	return &Connector{
		SettingsPath: path,
		Secrets:      config.DefaultSecrets(),
		Getenv:       os.Getenv,
		AWSProfiles:  config.DetectAWSProfiles,
	}, nil
}

func (c *Connector) getenv(key string) string {
	if c.Getenv == nil {
		return os.Getenv(key)
	}
	return strings.TrimSpace(c.Getenv(key))
}

// State reports which providers are connected and from where.
func (c *Connector) State() (ConnectState, error) {
	state := ConnectState{SettingsPath: c.SettingsPath, Issues: []string{}}
	settings, err := config.ReadSettings(c.SettingsPath)
	if err != nil {
		state.Issues = append(state.Issues, err.Error())
	}
	var issues []string
	cfg := config.LoadWith(c.Getenv, settings, nil)
	if settings.CloudflareTokenSaved && c.getenv("CLOUDFLARE_API_TOKEN") == "" && c.Secrets != nil {
		// Confirm the token is really in the keychain without returning it.
		if v, err := c.Secrets.Get(config.SecretCloudflareToken); err != nil {
			issues = append(issues, "Cloudflare API token: "+err.Error())
		} else {
			cfg.CloudflareAPIToken = v
		}
	}
	state.Issues = append(state.Issues, issues...)
	if c.AWSProfiles != nil {
		state.AWSProfiles = c.AWSProfiles()
	}
	if state.AWSProfiles == nil {
		state.AWSProfiles = []config.AWSProfileInfo{}
	}

	state.Providers = []ConnectProvider{
		c.awsCard(settings, cfg, state.AWSProfiles),
		c.gcpCard(settings, cfg),
		c.azureCard(settings, cfg),
		c.cloudflareCard(settings, cfg),
	}
	for _, p := range state.Providers {
		if p.Connected {
			state.AnyConnected = true
		}
	}
	return state, nil
}

func (c *Connector) overrides(keys ...string) []string {
	out := []string{}
	for _, k := range keys {
		if c.getenv(k) != "" {
			out = append(out, k)
		}
	}
	return out
}

func source(env []string, saved bool) string {
	switch {
	case len(env) > 0:
		return "environment"
	case saved:
		return "saved"
	default:
		return ""
	}
}

func (c *Connector) awsCard(s config.Settings, cfg config.Config, profiles []config.AWSProfileInfo) ConnectProvider {
	card := ConnectProvider{
		ID:           ProviderAWS,
		Name:         "AWS",
		EnvOverrides: c.overrides("AWS_PROFILE", "AWS_REGION", "AWS_ACCESS_KEY_ID"),
		Saved:        ConnectForm{AWSProfile: s.AWSProfile, AWSRegion: s.AWSRegion},
	}
	region := cfg.AWSRegion
	switch {
	case c.getenv("AWS_ACCESS_KEY_ID") != "":
		card.Connected = true
		card.Source = "environment"
		card.Summary = "access key from the environment, region " + region
	case cfg.AWSProfile != "":
		card.Connected = true
		card.Source = source(c.overrides("AWS_PROFILE"), s.AWSProfile != "")
		card.Summary = "profile " + cfg.AWSProfile + ", region " + region
	case len(profiles) > 0:
		card.Connected = true
		card.Source = "detected"
		name := profiles[0].Name
		card.Summary = "found " + plural(len(profiles), "profile") + " in ~/.aws; scans use " + name + ", region " + region
	}
	return card
}

func (c *Connector) gcpCard(s config.Settings, cfg config.Config) ConnectProvider {
	card := ConnectProvider{
		ID:           ProviderGCP,
		Name:         "Google Cloud",
		EnvOverrides: c.overrides("GCP_PROJECT", "GCP_BILLING_TABLE"),
		Saved:        ConnectForm{GCPProject: s.GCPProject, GCPBillingTable: s.GCPBillingTable},
	}
	if cfg.GCPProject != "" {
		card.Connected = true
		card.Source = source(c.overrides("GCP_PROJECT"), s.GCPProject != "")
		card.Summary = "project " + cfg.GCPProject
		if cfg.GCPBillingTable != "" {
			card.Summary += ", billing table " + cfg.GCPBillingTable
		}
	}
	return card
}

func (c *Connector) azureCard(s config.Settings, cfg config.Config) ConnectProvider {
	card := ConnectProvider{
		ID:           ProviderAzure,
		Name:         "Azure",
		EnvOverrides: c.overrides("AZURE_SUBSCRIPTION_ID", "AZURE_RESOURCE_GROUP"),
		Saved:        ConnectForm{AzureSubscription: s.AzureSubscription, AzureResourceGroup: s.AzureResourceGroup},
	}
	if cfg.AzureSubscription != "" {
		card.Connected = true
		card.Source = source(c.overrides("AZURE_SUBSCRIPTION_ID"), s.AzureSubscription != "")
		card.Summary = "subscription " + cfg.AzureSubscription
		if cfg.AzureResourceGroup != "" {
			card.Summary += ", resource group " + cfg.AzureResourceGroup
		}
	}
	return card
}

func (c *Connector) cloudflareCard(s config.Settings, cfg config.Config) ConnectProvider {
	card := ConnectProvider{
		ID:           ProviderCloudflare,
		Name:         "Cloudflare",
		EnvOverrides: c.overrides("CLOUDFLARE_ACCOUNT_ID", "CLOUDFLARE_API_TOKEN"),
		Saved:        ConnectForm{CloudflareAccountID: s.CloudflareAccountID},
		TokenSaved:   s.CloudflareTokenSaved,
	}
	if cloud.CloudflareConfigured(cfg.CloudflareAccountID, cfg.CloudflareAPIToken) {
		card.Connected = true
		card.Source = source(card.EnvOverrides, s.CloudflareAccountID != "")
		card.Summary = "account " + cfg.CloudflareAccountID + ", API token set (not shown)"
	} else if cfg.CloudflareAccountID != "" {
		card.Summary = "account " + cfg.CloudflareAccountID + ", API token missing"
	}
	return card
}

// Save stores one provider's settings. Non-secret values go to the settings
// file; the Cloudflare API token goes to the OS keychain.
func (c *Connector) Save(provider string, form ConnectForm) (ConnectState, error) {
	settings, err := config.ReadSettings(c.SettingsPath)
	if err != nil {
		return ConnectState{}, err
	}
	trim := strings.TrimSpace
	switch provider {
	case ProviderAWS:
		settings.AWSProfile = trim(form.AWSProfile)
		settings.AWSRegion = trim(form.AWSRegion)
	case ProviderGCP:
		if trim(form.GCPProject) == "" {
			return ConnectState{}, errors.New("enter a Google Cloud project ID")
		}
		settings.GCPProject = trim(form.GCPProject)
		settings.GCPBillingTable = trim(form.GCPBillingTable)
	case ProviderAzure:
		if trim(form.AzureSubscription) == "" {
			return ConnectState{}, errors.New("enter an Azure subscription ID")
		}
		settings.AzureSubscription = trim(form.AzureSubscription)
		settings.AzureResourceGroup = trim(form.AzureResourceGroup)
	case ProviderCloudflare:
		account := trim(form.CloudflareAccountID)
		token := trim(form.CloudflareAPIToken)
		if account == "" {
			return ConnectState{}, errors.New("enter a Cloudflare account ID")
		}
		if token == "" && !settings.CloudflareTokenSaved {
			return ConnectState{}, errors.New("enter a Cloudflare API token")
		}
		if token != "" {
			if c.Secrets == nil {
				return ConnectState{}, errors.New("no keychain is available to store the token")
			}
			if err := c.Secrets.Set(config.SecretCloudflareToken, token); err != nil {
				return ConnectState{}, fmt.Errorf("save the token in the keychain: %w", err)
			}
			settings.CloudflareTokenSaved = true
		}
		settings.CloudflareAccountID = account
	default:
		return ConnectState{}, fmt.Errorf("unknown provider %q", provider)
	}
	if err := config.WriteSettings(c.SettingsPath, settings); err != nil {
		return ConnectState{}, err
	}
	return c.State()
}

// Remove clears one provider's saved settings and, for Cloudflare, deletes
// the keychain item. Environment variables are not changed.
func (c *Connector) Remove(provider string) (ConnectState, error) {
	settings, err := config.ReadSettings(c.SettingsPath)
	if err != nil {
		return ConnectState{}, err
	}
	switch provider {
	case ProviderAWS:
		settings.AWSProfile = ""
		settings.AWSRegion = ""
	case ProviderGCP:
		settings.GCPProject = ""
		settings.GCPBillingTable = ""
	case ProviderAzure:
		settings.AzureSubscription = ""
		settings.AzureResourceGroup = ""
	case ProviderCloudflare:
		if c.Secrets != nil {
			if err := c.Secrets.Delete(config.SecretCloudflareToken); err != nil && !errors.Is(err, config.ErrSecretNotFound) {
				return ConnectState{}, fmt.Errorf("remove the token from the keychain: %w", err)
			}
		}
		settings.CloudflareAccountID = ""
		settings.CloudflareTokenSaved = false
	default:
		return ConnectState{}, fmt.Errorf("unknown provider %q", provider)
	}
	if err := config.WriteSettings(c.SettingsPath, settings); err != nil {
		return ConnectState{}, err
	}
	return c.State()
}

// Test runs a read-only inventory for one provider with the values in form,
// falling back to the effective configuration for empty fields (including
// the saved Cloudflare token). Nothing is saved and nothing is changed.
func (c *Connector) Test(ctx context.Context, provider string, form ConnectForm) TestResult {
	result := TestResult{Provider: provider}
	settings, err := config.ReadSettings(c.SettingsPath)
	if err != nil {
		result.Message = err.Error()
		return result
	}
	cfg := config.LoadWith(c.Getenv, settings, c.Secrets)
	trim := strings.TrimSpace
	set := func(dst *string, v string) {
		if trim(v) != "" {
			*dst = trim(v)
		}
	}
	switch provider {
	case ProviderAWS:
		set(&cfg.AWSProfile, form.AWSProfile)
		set(&cfg.AWSRegion, form.AWSRegion)
	case ProviderGCP:
		set(&cfg.GCPProject, form.GCPProject)
		set(&cfg.GCPBillingTable, form.GCPBillingTable)
		if cfg.GCPProject == "" {
			result.Message = "Enter a Google Cloud project ID first."
			return result
		}
	case ProviderAzure:
		set(&cfg.AzureSubscription, form.AzureSubscription)
		set(&cfg.AzureResourceGroup, form.AzureResourceGroup)
		if cfg.AzureSubscription == "" {
			result.Message = "Enter an Azure subscription ID first."
			return result
		}
	case ProviderCloudflare:
		set(&cfg.CloudflareAccountID, form.CloudflareAccountID)
		set(&cfg.CloudflareAPIToken, form.CloudflareAPIToken)
		if !cloud.CloudflareConfigured(cfg.CloudflareAccountID, cfg.CloudflareAPIToken) {
			result.Message = "Enter a Cloudflare account ID and API token first."
			return result
		}
	default:
		result.Message = fmt.Sprintf("unknown provider %q", provider)
		return result
	}
	timeout := c.Timeout
	if timeout <= 0 {
		timeout = 60 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	scan := c.Scan
	if scan == nil {
		scan = scanOne
	}
	n, err := scan(ctx, provider, cfg)
	secrets := []string{cfg.CloudflareAPIToken, trim(form.CloudflareAPIToken)}
	if err != nil {
		result.Message = redactWith(redactSecrets(err.Error()), secrets)
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			result.Message = "No answer within " + timeout.String() + ": " + result.Message
		}
		return result
	}
	result.OK = true
	result.Resources = n
	result.Message = "Connected. Read-only scan found " + plural(n, "resource") + "."
	return result
}

// scanOne inventories a single provider with the real SDK credential chain.
func scanOne(ctx context.Context, provider string, cfg config.Config) (int, error) {
	var p cloud.Provider
	switch provider {
	case ProviderAWS:
		p = cloud.NewAWSProviderWithProfile(cfg.AWSRegion, cfg.AWSProfile)
	case ProviderGCP:
		p = cloud.NewGCPProvider(cfg.GCPProject, cfg.GCPRegion)
	case ProviderAzure:
		p = cloud.NewAzureProvider(cfg.AzureSubscription, cfg.AzureResourceGroup)
	case ProviderCloudflare:
		p = cloud.NewCloudflareProvider(cfg.CloudflareAccountID, cfg.CloudflareAPIToken)
	default:
		return 0, fmt.Errorf("unknown provider %q", provider)
	}
	resources, err := p.Scan(ctx)
	return len(resources), err
}

func redactWith(msg string, secrets []string) string {
	for _, s := range secrets {
		if len(s) >= 4 {
			msg = strings.ReplaceAll(msg, s, "[redacted]")
		}
	}
	return msg
}

func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return fmt.Sprintf("%d %ss", n, word)
}
