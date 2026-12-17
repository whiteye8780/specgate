package config_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/whiteye8780/specgate/internal/config"
	"github.com/whiteye8780/specgate/internal/specdef"
)

func TestLoadValidAndEmpty(t *testing.T) {
	dir := t.TempDir()
	validPath := filepath.Join(dir, "specgate.yaml")
	if err := os.WriteFile(validPath, []byte("version: 1\nprofile: lite\nui: mui\nrules:\n  SG010: off\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(validPath)
	if err != nil {
		t.Fatalf("Load valid config failed: %v", err)
	}
	if cfg.Profile != "lite" || cfg.UI != "mui" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
	if cfg.EffectiveSeverity(specdef.RuleSG010) != specdef.SeverityOff {
		t.Errorf("expected SG010 off, got %s", cfg.EffectiveSeverity(specdef.RuleSG010))
	}

	emptyPath := filepath.Join(dir, "empty.yaml")
	if err := os.WriteFile(emptyPath, []byte(""), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := config.Load(emptyPath); err != nil {
		t.Fatalf("Load empty config should use defaults, got: %v", err)
	}
}

func TestLoadRejectsUnknownFieldsAndBadVersion(t *testing.T) {
	dir := t.TempDir()

	unknownPath := filepath.Join(dir, "unknown.yaml")
	if err := os.WriteFile(unknownPath, []byte("version: 1\nunknown_typo: true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := config.Load(unknownPath); err == nil {
		t.Fatalf("expected error for unknown key in specgate.yaml")
	}

	badVerPath := filepath.Join(dir, "badver.yaml")
	if err := os.WriteFile(badVerPath, []byte("version: 99\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := config.Load(badVerPath); err == nil {
		t.Fatalf("expected error for unsupported version 99")
	}
}

func TestFindAndLoadFromSubdir(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "specs", "features", "demo")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "specgate.yaml"), []byte("version: 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, foundRoot, err := config.FindAndLoad(sub)
	if err != nil {
		t.Fatalf("FindAndLoad failed: %v", err)
	}
	if foundRoot != root {
		t.Fatalf("expected root %s, got %s", root, foundRoot)
	}

	other := t.TempDir()
	_, _, err = config.FindAndLoad(other)
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected os.ErrNotExist when config missing, got %v", err)
	}
}
