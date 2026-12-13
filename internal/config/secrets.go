package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/zalando/go-keyring"
)

// KeyringService is the service name CloudRipper uses in the OS keychain
// (macOS Keychain, Windows Credential Manager, or the Secret Service on Linux).
const KeyringService = "cloudripper"

// SecretCloudflareToken is the keychain item that holds the Cloudflare API token.
const SecretCloudflareToken = "cloudflare_api_token"

// NoKeyringEnv disables keychain reads and writes when set to 1 or true.
const NoKeyringEnv = "CLOUDRIPPER_NO_KEYRING"

// ErrSecretNotFound means the keychain has no item for the key.
var ErrSecretNotFound = errors.New("secret not found in the keychain")

// ErrKeyringDisabled means CLOUDRIPPER_NO_KEYRING is set.
var ErrKeyringDisabled = errors.New("keychain access is disabled (" + NoKeyringEnv + " is set)")

// SecretStore keeps secrets out of the settings file.
type SecretStore interface {
	Get(key string) (string, error)
	Set(key, value string) error
	Delete(key string) error
}

// DefaultSecrets returns the OS keychain store, or a disabled store when
// CLOUDRIPPER_NO_KEYRING is set.
func DefaultSecrets() SecretStore {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(NoKeyringEnv))) {
	case "1", "true", "yes":
		return disabledStore{}
	}
	return keyringStore{timeout: 15 * time.Second}
}

type keyringStore struct {
	timeout time.Duration
}

func (k keyringStore) Get(key string) (string, error) {
	var value string
	err := k.withTimeout(func() error {
		v, err := keyring.Get(KeyringService, key)
		value = v
		return err
	})
	return value, err
}

func (k keyringStore) Set(key, value string) error {
	return k.withTimeout(func() error { return keyring.Set(KeyringService, key, value) })
}

func (k keyringStore) Delete(key string) error {
	return k.withTimeout(func() error { return keyring.Delete(KeyringService, key) })
}

// withTimeout keeps a missing or stuck Secret Service on Linux from hanging
// a CLI command. Errors never include the secret value.
func (k keyringStore) withTimeout(fn func() error) error {
	done := make(chan error, 1)
	go func() { done <- fn() }()
	select {
	case err := <-done:
		if errors.Is(err, keyring.ErrNotFound) {
			return ErrSecretNotFound
		}
		if err != nil {
			return fmt.Errorf("keychain: %w", err)
		}
		return nil
	case <-time.After(k.timeout):
		return fmt.Errorf("keychain: no answer after %s", k.timeout)
	}
}

type disabledStore struct{}

func (disabledStore) Get(string) (string, error) { return "", ErrKeyringDisabled }
func (disabledStore) Set(string, string) error   { return ErrKeyringDisabled }
func (disabledStore) Delete(string) error        { return ErrKeyringDisabled }

// MemorySecrets is an in-memory SecretStore for tests.
type MemorySecrets struct {
	mu     sync.Mutex
	values map[string]string
}

// NewMemorySecrets returns an empty in-memory store.
func NewMemorySecrets() *MemorySecrets {
	return &MemorySecrets{values: map[string]string{}}
}

func (m *MemorySecrets) Get(key string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.values[key]
	if !ok {
		return "", ErrSecretNotFound
	}
	return v, nil
}

func (m *MemorySecrets) Set(key, value string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.values[key] = value
	return nil
}

func (m *MemorySecrets) Delete(key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.values[key]; !ok {
		return ErrSecretNotFound
	}
	delete(m.values, key)
	return nil
}

var (
	knownMu      sync.Mutex
	knownSecrets = map[string]struct{}{}
)

// rememberSecret records a secret read from the keychain so error messages
// can be redacted even though it is not in the environment.
func rememberSecret(value string) {
	if len(value) < 4 {
		return
	}
	knownMu.Lock()
	knownSecrets[value] = struct{}{}
	knownMu.Unlock()
}

// KnownSecrets returns secret values this process read from the keychain.
// Callers use it only to redact messages; never print the values.
func KnownSecrets() []string {
	knownMu.Lock()
	defer knownMu.Unlock()
	out := make([]string, 0, len(knownSecrets))
	for v := range knownSecrets {
		out = append(out, v)
	}
	return out
}
