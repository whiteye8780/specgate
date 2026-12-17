package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/whiteye8780/specgate/internal/specdef"
	"gopkg.in/yaml.v3"
)

// Config represents specgate.yaml.
type Config struct {
	Version  int               `yaml:"version"`
	SpecsDir string            `yaml:"specs_dir"`
	Profile  string            `yaml:"profile"`
	UI       string            `yaml:"ui"`
	UIStates []string          `yaml:"ui_states"`
	Rules    map[string]string `yaml:"rules,omitempty"`
}

// Default returns a Config populated with default values.
func Default() *Config {
	states := make([]string, len(specdef.DefaultUIStates))
	copy(states, specdef.DefaultUIStates)
	return &Config{
		Version:  specdef.ConfigVersion,
		SpecsDir: specdef.DefaultSpecsDir,
		Profile:  specdef.DefaultProfile,
		UI:       specdef.DefaultUI,
		UIStates: states,
		Rules:    map[string]string{},
	}
}

// Load reads and validates specgate.yaml from the given path.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	cfg := Default()
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(cfg); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("invalid %s: %w", path, err)
	}
	if cfg.SpecsDir == "" {
		cfg.SpecsDir = specdef.DefaultSpecsDir
	}
	if cfg.Profile == "" {
		cfg.Profile = specdef.DefaultProfile
	}
	if cfg.UI == "" {
		cfg.UI = specdef.DefaultUI
	}
	if len(cfg.UIStates) == 0 {
		cfg.UIStates = append([]string(nil), specdef.DefaultUIStates...)
	}
	if cfg.Rules == nil {
		cfg.Rules = map[string]string{}
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

// FindAndLoad searches for specgate.yaml in startDir and parent directories.
// Returns the loaded config, the root directory containing specgate.yaml, and error.
// If no specgate.yaml is found, returns Default() and startDir with os.ErrNotExist.
func FindAndLoad(startDir string) (*Config, string, error) {
	abs, err := filepath.Abs(startDir)
	if err != nil {
		return nil, "", err
	}
	dir := abs
	for {
		candidate := filepath.Join(dir, specdef.ConfigFileName)
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			cfg, err := Load(candidate)
			if err != nil {
				return nil, dir, err
			}
			return cfg, dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return Default(), abs, os.ErrNotExist
		}
		dir = parent
	}
}

// Validate checks that config fields contain allowed values.
func (c *Config) Validate() error {
	if c.Version != specdef.ConfigVersion {
		return fmt.Errorf("unsupported config version %d (expected: %d)", c.Version, specdef.ConfigVersion)
	}
	if !specdef.ContainsString(specdef.AllowedProfiles, c.Profile) {
		return fmt.Errorf("invalid profile %q (allowed: %v)", c.Profile, specdef.AllowedProfiles)
	}
	if !specdef.ContainsString(specdef.AllowedUI, c.UI) {
		return fmt.Errorf("invalid ui %q (allowed: %v)", c.UI, specdef.AllowedUI)
	}
	for id, sev := range c.Rules {
		if _, ok := specdef.RuleMetaByID(id); !ok {
			return fmt.Errorf("unknown rule ID %q in rules config", id)
		}
		if !specdef.ContainsString(specdef.AllowedSeverities, sev) {
			return fmt.Errorf("invalid severity %q for rule %s (allowed: %v)", sev, id, specdef.AllowedSeverities)
		}
	}
	return nil
}

// EffectiveSeverity returns the configured severity for a rule, or its default.
func (c *Config) EffectiveSeverity(ruleID string) string {
	if c != nil && c.Rules != nil {
		if sev, ok := c.Rules[ruleID]; ok {
			return sev
		}
	}
	if meta, ok := specdef.RuleMetaByID(ruleID); ok {
		return meta.DefaultSeverity
	}
	return specdef.SeverityError
}
