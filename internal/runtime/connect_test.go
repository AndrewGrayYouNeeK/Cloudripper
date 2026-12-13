package runtime

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/AndrewGrayYouNeeK/Cloudripper/internal/config"
)

type scanCall struct {
	provider string
	cfg      config.Config
}

func newTestConnector(t *testing.T, env map[string]string) (*Connector, *config.MemorySecrets, *[]scanCall) {
	t.Helper()
	secrets := config.NewMemorySecrets()
	calls := &[]scanCall{}
	c := &Connector{
		SettingsPath: filepath.Join(t.TempDir(), "cloudripper", "config.json"),
		Secrets:      secrets,
		Getenv:       func(k string) string { return env[k] },
		AWSProfiles:  func() []config.AWSProfileInfo { return nil },
		Scan: func(_ context.Context, provider string, cfg config.Config) (int, error) {
			*calls = append(*calls, scanCall{provider, cfg})
			return 3, nil
		},
	}
	return c, secrets, calls
}

func find(t *testing.T, s ConnectState, id string) ConnectProvider {
	t.Helper()
	for _, p := range s.Providers {
		if p.ID == id {
			return p
		}
	}
	t.Fatalf("provider %s missing", id)
	return ConnectProvider{}
}

func TestConnectStateEmpty(t *testing.T) {
	c, _, _ := newTestConnector(t, nil)
	s, err := c.State()
	if err != nil {
		t.Fatal(err)
	}
	if s.AnyConnected || len(s.Providers) != 4 {
		t.Fatalf("state = %+v", s)
	}
}

func TestConnectSaveCloudflareStoresTokenInKeychainOnly(t *testing.T) {
	c, secrets, _ := newTestConnector(t, nil)
	const token = "cf-secret-token-value"
	if _, err := c.Save(ProviderCloudflare, ConnectForm{CloudflareAccountID: "acct1"}); err == nil {
		t.Fatal("expected an error without a token")
	}
	s, err := c.Save(ProviderCloudflare, ConnectForm{CloudflareAccountID: " acct1 ", CloudflareAPIToken: token})
	if err != nil {
		t.Fatal(err)
	}
	if v, _ := secrets.Get(config.SecretCloudflareToken); v != token {
		t.Fatal("token was not saved to the keychain")
	}
	data, err := os.ReadFile(c.SettingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), token) {
		t.Fatal("settings file contains the token")
	}
	cf := find(t, s, ProviderCloudflare)
	if !cf.Connected || !cf.TokenSaved || cf.Source != "saved" || cf.Saved.CloudflareAccountID != "acct1" {
		t.Fatalf("cloudflare card = %+v", cf)
	}
	if !s.AnyConnected {
		t.Fatal("AnyConnected should be true")
	}
	if strings.Contains(cf.Summary, token) || cf.Saved.CloudflareAPIToken != "" {
		t.Fatal("state leaks the token")
	}

	// Saving again without a token keeps the saved one.
	if _, err := c.Save(ProviderCloudflare, ConnectForm{CloudflareAccountID: "acct2"}); err != nil {
		t.Fatal(err)
	}
	if v, _ := secrets.Get(config.SecretCloudflareToken); v != token {
		t.Fatal("token changed on a save without a token")
	}

	s, err = c.Remove(ProviderCloudflare)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := secrets.Get(config.SecretCloudflareToken); !errors.Is(err, config.ErrSecretNotFound) {
		t.Fatal("token still in the keychain after Remove")
	}
	if cf := find(t, s, ProviderCloudflare); cf.Connected || cf.TokenSaved {
		t.Fatalf("after remove = %+v", cf)
	}
	// Removing twice is fine.
	if _, err := c.Remove(ProviderCloudflare); err != nil {
		t.Fatal(err)
	}
}

func TestConnectSaveRemoveGCPAzureAWS(t *testing.T) {
	c, _, _ := newTestConnector(t, nil)
	if _, err := c.Save(ProviderGCP, ConnectForm{}); err == nil {
		t.Fatal("GCP needs a project")
	}
	if _, err := c.Save(ProviderAzure, ConnectForm{}); err == nil {
		t.Fatal("Azure needs a subscription")
	}
	if _, err := c.Save(ProviderGCP, ConnectForm{GCPProject: "proj", GCPBillingTable: "p.d.t"}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Save(ProviderAzure, ConnectForm{AzureSubscription: "sub", AzureResourceGroup: "rg"}); err != nil {
		t.Fatal(err)
	}
	s, err := c.Save(ProviderAWS, ConnectForm{AWSProfile: "dev", AWSRegion: "eu-west-1"})
	if err != nil {
		t.Fatal(err)
	}
	if g := find(t, s, ProviderGCP); !g.Connected || g.Saved.GCPBillingTable != "p.d.t" {
		t.Fatalf("gcp = %+v", g)
	}
	if a := find(t, s, ProviderAzure); !a.Connected || a.Saved.AzureResourceGroup != "rg" {
		t.Fatalf("azure = %+v", a)
	}
	if a := find(t, s, ProviderAWS); !a.Connected || a.Summary != "profile dev, region eu-west-1" {
		t.Fatalf("aws = %+v", a)
	}
	// The CLI reads the same file.
	settings, _ := config.ReadSettings(c.SettingsPath)
	cfg := config.LoadWith(func(string) string { return "" }, settings, nil)
	if cfg.GCPProject != "proj" || cfg.AzureSubscription != "sub" || cfg.AWSProfile != "dev" || cfg.AWSRegion != "eu-west-1" {
		t.Fatalf("cfg = %+v", cfg)
	}
	for _, p := range []string{ProviderGCP, ProviderAzure, ProviderAWS} {
		if s, err = c.Remove(p); err != nil {
			t.Fatal(err)
		}
	}
	if s.AnyConnected {
		t.Fatalf("still connected: %+v", s)
	}
	if _, err := c.Save("nope", ConnectForm{}); err == nil {
		t.Fatal("unknown provider should fail")
	}
}

func TestConnectEnvironmentOverridesAndDetection(t *testing.T) {
	c, _, _ := newTestConnector(t, map[string]string{"GCP_PROJECT": "env-proj", "CLOUDFLARE_ACCOUNT_ID": "a", "CLOUDFLARE_API_TOKEN": "t0ken"})
	c.AWSProfiles = func() []config.AWSProfileInfo { return []config.AWSProfileInfo{{Name: "default"}} }
	if _, err := c.Save(ProviderGCP, ConnectForm{GCPProject: "saved-proj"}); err != nil {
		t.Fatal(err)
	}
	s, err := c.State()
	if err != nil {
		t.Fatal(err)
	}
	g := find(t, s, ProviderGCP)
	if g.Source != "environment" || g.Summary != "project env-proj" || len(g.EnvOverrides) != 1 || g.Saved.GCPProject != "saved-proj" {
		t.Fatalf("gcp = %+v", g)
	}
	if cf := find(t, s, ProviderCloudflare); !cf.Connected || cf.Source != "environment" {
		t.Fatalf("cloudflare = %+v", cf)
	}
	if aws := find(t, s, ProviderAWS); !aws.Connected || aws.Source != "detected" {
		t.Fatalf("aws = %+v", aws)
	}
}

func TestConnectTestUsesFormThenSaved(t *testing.T) {
	c, _, calls := newTestConnector(t, nil)
	if _, err := c.Save(ProviderCloudflare, ConnectForm{CloudflareAccountID: "acct", CloudflareAPIToken: "saved-token"}); err != nil {
		t.Fatal(err)
	}
	r := c.Test(context.Background(), ProviderCloudflare, ConnectForm{})
	if !r.OK || r.Resources != 3 || !strings.Contains(r.Message, "3 resources") {
		t.Fatalf("result = %+v", r)
	}
	if got := (*calls)[0].cfg; got.CloudflareAPIToken != "saved-token" || got.CloudflareAccountID != "acct" {
		t.Fatal("test did not use the saved account and token")
	}
	c.Test(context.Background(), ProviderCloudflare, ConnectForm{CloudflareAccountID: "typed", CloudflareAPIToken: "typed-token"})
	if got := (*calls)[1].cfg; got.CloudflareAPIToken != "typed-token" || got.CloudflareAccountID != "typed" {
		t.Fatal("test did not use the typed values")
	}
	r = c.Test(context.Background(), ProviderAWS, ConnectForm{AWSProfile: "dev", AWSRegion: "ap-south-1"})
	if got := (*calls)[2].cfg; !r.OK || got.AWSProfile != "dev" || got.AWSRegion != "ap-south-1" {
		t.Fatalf("aws test cfg = %+v", got)
	}
}

func TestConnectTestRequiresFieldsAndRedactsErrors(t *testing.T) {
	c, _, calls := newTestConnector(t, nil)
	for _, p := range []string{ProviderGCP, ProviderAzure, ProviderCloudflare} {
		r := c.Test(context.Background(), p, ConnectForm{})
		if r.OK || r.Message == "" {
			t.Fatalf("%s: %+v", p, r)
		}
	}
	if len(*calls) != 0 {
		t.Fatal("scan ran without required fields")
	}
	const token = "typed-secret-token"
	c.Scan = func(context.Context, string, config.Config) (int, error) {
		return 0, errors.New("403 Forbidden for token " + token)
	}
	r := c.Test(context.Background(), ProviderCloudflare, ConnectForm{CloudflareAccountID: "a", CloudflareAPIToken: token})
	if r.OK || strings.Contains(r.Message, token) || !strings.Contains(r.Message, "403 Forbidden") {
		t.Fatalf("result = %+v", r)
	}
	if r := c.Test(context.Background(), "nope", ConnectForm{}); r.OK {
		t.Fatal("unknown provider should fail")
	}
}
