package config

import (
	"bufio"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// AWSProfileInfo describes a profile found in the shared AWS files.
// It never holds an access key, secret key, or session token.
type AWSProfileInfo struct {
	Name   string `json:"name"`
	Region string `json:"region,omitempty"`
}

// AWSConfigPaths returns the shared config and credentials file paths,
// honoring AWS_CONFIG_FILE and AWS_SHARED_CREDENTIALS_FILE.
func AWSConfigPaths() (configPath, credentialsPath string) {
	home, _ := os.UserHomeDir()
	configPath = strings.TrimSpace(os.Getenv("AWS_CONFIG_FILE"))
	if configPath == "" && home != "" {
		configPath = filepath.Join(home, ".aws", "config")
	}
	credentialsPath = strings.TrimSpace(os.Getenv("AWS_SHARED_CREDENTIALS_FILE"))
	if credentialsPath == "" && home != "" {
		credentialsPath = filepath.Join(home, ".aws", "credentials")
	}
	return configPath, credentialsPath
}

// DetectAWSProfiles lists profile names from the shared AWS files.
// Only section headers and region lines are read into memory; key values
// are skipped.
func DetectAWSProfiles() []AWSProfileInfo {
	configPath, credentialsPath := AWSConfigPaths()
	return MergeAWSProfiles(readAWSProfiles(configPath, true), readAWSProfiles(credentialsPath, false))
}

func readAWSProfiles(path string, isConfig bool) []AWSProfileInfo {
	if path == "" {
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	return ParseAWSProfiles(bufio.NewScanner(f), isConfig)
}

// ParseAWSProfiles reads profile sections from an AWS shared file.
// In the config file, sections are [default] and [profile name];
// [sso-session ...] and [services ...] sections are not profiles.
// In the credentials file, every section is a profile.
func ParseAWSProfiles(sc *bufio.Scanner, isConfig bool) []AWSProfileInfo {
	var out []AWSProfileInfo
	current := -1
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			current = -1
			name := strings.TrimSpace(line[1 : len(line)-1])
			if isConfig {
				switch {
				case name == "default":
				case strings.HasPrefix(name, "profile "):
					name = strings.TrimSpace(strings.TrimPrefix(name, "profile "))
				default:
					continue
				}
			}
			if name == "" {
				continue
			}
			out = append(out, AWSProfileInfo{Name: name})
			current = len(out) - 1
			continue
		}
		if current < 0 {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		if strings.EqualFold(strings.TrimSpace(key), "region") {
			out[current].Region = strings.TrimSpace(value)
		}
	}
	return out
}

// MergeAWSProfiles combines config and credentials profiles by name.
// A region from the config file wins. The result is sorted with default first.
func MergeAWSProfiles(lists ...[]AWSProfileInfo) []AWSProfileInfo {
	byName := map[string]AWSProfileInfo{}
	for _, list := range lists {
		for _, p := range list {
			prev, ok := byName[p.Name]
			if !ok {
				byName[p.Name] = p
				continue
			}
			if prev.Region == "" {
				prev.Region = p.Region
			}
			byName[p.Name] = prev
		}
	}
	out := make([]AWSProfileInfo, 0, len(byName))
	for _, p := range byName {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Name == "default" {
			return out[j].Name != "default"
		}
		if out[j].Name == "default" {
			return false
		}
		return out[i].Name < out[j].Name
	})
	return out
}
