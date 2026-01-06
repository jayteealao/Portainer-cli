package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Profile holds connection details for Portainer.
type Profile struct {
	Name       string        `mapstructure:"name" yaml:"name"`
	BaseURL    string        `mapstructure:"base_url" yaml:"base_url"`
	APIKey     string        `mapstructure:"api_key" yaml:"api_key"`
	JWT        string        `mapstructure:"jwt" yaml:"jwt"`
	Insecure   bool          `mapstructure:"insecure" yaml:"insecure"`
	CAFile     string        `mapstructure:"ca_file" yaml:"ca_file"`
	ClientCert string        `mapstructure:"client_cert" yaml:"client_cert"`
	ClientKey  string        `mapstructure:"client_key" yaml:"client_key"`
	PathPrefix string        `mapstructure:"path_prefix" yaml:"path_prefix"`
	Timeout    time.Duration `mapstructure:"timeout" yaml:"timeout"`
}

// ProfileOverrides represent CLI flag overrides applied on top of a profile.
type ProfileOverrides struct {
	BaseURL    string
	APIKey     string
	JWT        string
	Insecure   bool
	CAFile     string
	ClientCert string
	ClientKey  string
	PathPrefix string
	Timeout    time.Duration
}

// WithOverrides merges the overrides into the profile.
func (p *Profile) WithOverrides(o ProfileOverrides) *Profile {
	merged := *p
	if o.BaseURL != "" {
		merged.BaseURL = o.BaseURL
	}
	if o.APIKey != "" {
		merged.APIKey = o.APIKey
	}
	if o.JWT != "" {
		merged.JWT = o.JWT
	}
	if o.CAFile != "" {
		merged.CAFile = o.CAFile
	}
	if o.ClientCert != "" {
		merged.ClientCert = o.ClientCert
	}
	if o.ClientKey != "" {
		merged.ClientKey = o.ClientKey
	}
	if o.PathPrefix != "" {
		merged.PathPrefix = o.PathPrefix
	}
	if o.Timeout != 0 {
		merged.Timeout = o.Timeout
	}
	merged.Insecure = merged.Insecure || o.Insecure
	return &merged
}

// Manager handles loading/saving configuration.
type Manager struct {
	path     string
	profiles map[string]*Profile
}

// NewManager loads a configuration file or initializes a default profile.
func NewManager(path string) (*Manager, error) {
	resolvedPath := expandHome(path)
	v := viper.New()
	v.SetConfigFile(resolvedPath)
	v.SetConfigType("yaml")

	profiles := make(map[string]*Profile)

	if _, err := os.Stat(resolvedPath); err == nil {
		if err := v.ReadInConfig(); err != nil {
			return nil, fmt.Errorf("failed to read config: %w", err)
		}
		if err := v.UnmarshalKey("profiles", &profiles); err != nil {
			return nil, fmt.Errorf("failed to parse profiles: %w", err)
		}
	}

	if _, ok := profiles["default"]; !ok {
		profiles["default"] = &Profile{Name: "default", Timeout: 30 * time.Second}
	}

	return &Manager{path: resolvedPath, profiles: profiles}, nil
}

// ResolveProfile returns a profile by name.
func (m *Manager) ResolveProfile(name string) (*Profile, error) {
	if p, ok := m.profiles[name]; ok {
		return p, nil
	}
	return nil, fmt.Errorf("profile %s not found", name)
}

// UpsertProfile stores a profile.
func (m *Manager) UpsertProfile(p Profile) {
	if p.Timeout == 0 {
		p.Timeout = 30 * time.Second
	}
	m.profiles[p.Name] = &p
}

// List returns all profiles.
func (m *Manager) List() []*Profile {
	out := make([]*Profile, 0, len(m.profiles))
	for _, p := range m.profiles {
		out = append(out, p)
	}
	return out
}

// Save persists configuration to disk.
func (m *Manager) Save() error {
	dir := filepath.Dir(m.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	v := viper.New()
	v.Set("profiles", m.profiles)

	if err := v.WriteConfigAs(m.path); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}
	return nil
}

func expandHome(path string) string {
	if strings.HasPrefix(path, "~") {
		home, err := os.UserHomeDir()
		if err == nil {
			return filepath.Join(home, strings.TrimPrefix(path, "~"))
		}
	}
	return path
}

// Validate ensures minimal fields exist.
func (p *Profile) Validate() error {
	if p.BaseURL == "" {
		return errors.New("base_url is required")
	}
	return nil
}
