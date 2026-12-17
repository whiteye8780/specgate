package mock_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/whiteye8780/specgate/internal/mock"
)

func TestHashFileIgnoresCRLFAndFrontmatter(t *testing.T) {
	dir := t.TempDir()

	pLF := filepath.Join(dir, "lf.md")
	pCRLF := filepath.Join(dir, "crlf.md")
	pBOMCRLF := filepath.Join(dir, "bom_crlf.md")
	pStatusChanged := filepath.Join(dir, "status.md")
	pBodyChanged := filepath.Join(dir, "body.md")

	lf := "---\nid: feat-a-ui\nstatus: mock-approved\nprofile: standard\n---\n\n# UI\n\nHello\n"
	crlf := "---\r\nid: feat-a-ui\r\nstatus: mock-approved\r\nprofile: standard\r\n---\r\n\r\n# UI\r\n\r\nHello\r\n"
	bomCRLF := "\uFEFF" + crlf
	statusChanged := "---\nid: feat-a-ui\nstatus: ready-for-dev\nprofile: standard\n---\n\n# UI\n\nHello\n"
	bodyChanged := "---\nid: feat-a-ui\nstatus: ready-for-dev\nprofile: standard\n---\n\n# UI\n\nChanged\n"

	for p, c := range map[string]string{
		pLF:            lf,
		pCRLF:          crlf,
		pBOMCRLF:       bomCRLF,
		pStatusChanged: statusChanged,
		pBodyChanged:   bodyChanged,
	} {
		if err := os.WriteFile(p, []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	hLF, err := mock.HashFile(pLF)
	if err != nil {
		t.Fatal(err)
	}
	hCRLF, err := mock.HashFile(pCRLF)
	if err != nil {
		t.Fatal(err)
	}
	hBOMCRLF, err := mock.HashFile(pBOMCRLF)
	if err != nil {
		t.Fatal(err)
	}
	hStatus, err := mock.HashFile(pStatusChanged)
	if err != nil {
		t.Fatal(err)
	}
	hBody, err := mock.HashFile(pBodyChanged)
	if err != nil {
		t.Fatal(err)
	}

	if hLF != hCRLF {
		t.Errorf("LF and CRLF hashes must match: %s vs %s", hLF, hCRLF)
	}
	if hLF != hBOMCRLF {
		t.Errorf("LF and UTF-8 BOM + CRLF hashes must match: %s vs %s", hLF, hBOMCRLF)
	}
	if hLF != hStatus {
		t.Errorf("frontmatter status change must not invalidate hash: %s vs %s", hLF, hStatus)
	}
	if hLF == hBody {
		t.Errorf("body change must produce a different hash")
	}
}

func TestApproveFeatureAndTargetUIFile(t *testing.T) {
	featDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(featDir, "spec.md"), []byte("# Spec\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Lite profile falls back to spec.md.
	target, err := mock.TargetUIFile(featDir)
	if err != nil || filepath.Base(target) != "spec.md" {
		t.Fatalf("expected spec.md fallback, got %s, err=%v", target, err)
	}

	// Standard profile prefers ui.md.
	if err := os.WriteFile(filepath.Join(featDir, "ui.md"), []byte("# UI\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	approval, uiFile, err := mock.ApproveFeature(featDir, "ok")
	if err != nil {
		t.Fatalf("ApproveFeature failed: %v", err)
	}
	if filepath.Base(uiFile) != "ui.md" || !approval.Approved || approval.UISHA256 == "" {
		t.Fatalf("unexpected approval: %+v, file=%s", approval, uiFile)
	}
}
