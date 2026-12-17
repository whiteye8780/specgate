package mock

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/whiteye8780/specgate/internal/specdef"
	"gopkg.in/yaml.v3"
)

// Approval represents mock-approved.yaml.
type Approval struct {
	Approved   bool   `yaml:"approved"`
	ApprovedAt string `yaml:"approved_at"`
	UISHA256   string `yaml:"ui_sha256"`
	Note       string `yaml:"note"`
}

// HashFile computes the lowercase hex SHA-256 digest of a file's body
// after stripping an optional UTF-8 BOM, normalizing line endings to LF,
// and stripping leading YAML frontmatter.
func HashFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	content := strings.TrimPrefix(string(data), "\uFEFF")
	normalized := normalizeNewlines(content)
	body := stripFrontmatter(normalized)
	sum := sha256.Sum256([]byte(body))
	return hex.EncodeToString(sum[:]), nil
}

func normalizeNewlines(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.ReplaceAll(s, "\r", "\n")
}

func stripFrontmatter(s string) string {
	lines := strings.Split(s, "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return s
	}
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			return strings.Join(lines[i+1:], "\n")
		}
	}
	return s
}

// TargetUIFile resolves the UI spec file for a feature directory:
// ui.md if present (standard profile), otherwise spec.md (lite profile).
func TargetUIFile(featureDir string) (string, error) {
	uiPath := filepath.Join(featureDir, specdef.UIFileName)
	if info, err := os.Stat(uiPath); err == nil && !info.IsDir() {
		return uiPath, nil
	}
	specPath := filepath.Join(featureDir, specdef.SpecFileName)
	if info, err := os.Stat(specPath); err == nil && !info.IsDir() {
		return specPath, nil
	}
	return "", fmt.Errorf("neither %s nor %s found in %s", specdef.UIFileName, specdef.SpecFileName, featureDir)
}

// ReadApproval reads and parses mock-approved.yaml.
func ReadApproval(path string) (*Approval, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var a Approval
	if err := yaml.Unmarshal(data, &a); err != nil {
		return nil, fmt.Errorf("invalid %s: %w", path, err)
	}
	return &a, nil
}

// WriteApproval writes mock-approved.yaml with standard formatting.
func WriteApproval(path string, a Approval) error {
	if a.ApprovedAt == "" {
		a.ApprovedAt = time.Now().UTC().Format(time.RFC3339)
	}
	data, err := yaml.Marshal(&a)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// ApproveFeature computes the hash of the feature's UI spec and writes mock-approved.yaml.
func ApproveFeature(featureDir, note string) (Approval, string, error) {
	uiFile, err := TargetUIFile(featureDir)
	if err != nil {
		return Approval{}, "", err
	}
	hash, err := HashFile(uiFile)
	if err != nil {
		return Approval{}, "", err
	}
	approval := Approval{
		Approved:   true,
		ApprovedAt: time.Now().UTC().Format(time.RFC3339),
		UISHA256:   hash,
		Note:       note,
	}
	outPath := filepath.Join(featureDir, specdef.MockApprovedFileName)
	if err := WriteApproval(outPath, approval); err != nil {
		return Approval{}, "", err
	}
	return approval, uiFile, nil
}
