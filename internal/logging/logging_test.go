package logging

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestResolveDefaultsAndEnv(t *testing.T) {
	opts, err := Resolve(Options{}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if opts.Level != DefaultLevel || opts.Format != DefaultFormat {
		t.Fatalf("got level=%q format=%q, want %q/%q", opts.Level, opts.Format, DefaultLevel, DefaultFormat)
	}

	env := func(k string) string {
		switch k {
		case EnvLogLevel:
			return "DEBUG"
		case EnvLogFormat:
			return "JSON"
		default:
			return ""
		}
	}
	opts, err = Resolve(Options{}, env)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if opts.Level != "debug" || opts.Format != "json" {
		t.Fatalf("got level=%q format=%q, want debug/json", opts.Level, opts.Format)
	}

	// Explicit CLI flags override env vars.
	opts, err = Resolve(Options{
		Level:     "error",
		Format:    "text",
		LevelSet:  true,
		FormatSet: true,
	}, env)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if opts.Level != "error" || opts.Format != "text" {
		t.Fatalf("got level=%q format=%q, want error/text", opts.Level, opts.Format)
	}
}

func TestResolveValidation(t *testing.T) {
	if _, err := Resolve(Options{Verbose: true, Quiet: true}, nil); err == nil {
		t.Fatal("expected error when both verbose and quiet are set")
	}
	if _, err := Resolve(Options{Level: "trace", LevelSet: true}, nil); err == nil {
		t.Fatal("expected error for invalid log level")
	}
	if _, err := Resolve(Options{Format: "xml", FormatSet: true}, nil); err == nil {
		t.Fatal("expected error for invalid log format")
	}
}

func TestNewTextJSONAndQuiet(t *testing.T) {
	var buf bytes.Buffer
	l, err := New(&buf, Options{Level: "info", Format: "json"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	l.Debug("ignored")
	l.Info("hello", "k", "v")

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 1 {
		t.Fatalf("expected 1 log line, got %d (%q)", len(lines), buf.String())
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(lines[0]), &payload); err != nil {
		t.Fatalf("expected valid json log line, got %v", err)
	}
	if payload["msg"] != "hello" || payload["k"] != "v" {
		t.Fatalf("unexpected json payload: %v", payload)
	}

	buf.Reset()
	q, err := New(&buf, Options{Level: "debug", Format: "text", Quiet: true})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	q.Error("suppressed")
	if buf.Len() != 0 {
		t.Fatalf("expected no output in quiet mode, got %q", buf.String())
	}
}

func TestContextHelpers(t *testing.T) {
	if FromContext(context.Background()) == nil {
		t.Fatal("expected non-nil discard logger")
	}
	var buf bytes.Buffer
	l, _ := New(&buf, Options{Level: "info", Format: "text"})
	ctx := WithContext(context.Background(), l)
	FromContext(ctx).Info("ctx-ok")
	if !strings.Contains(buf.String(), "ctx-ok") {
		t.Fatalf("expected log message in buffer, got %q", buf.String())
	}
}
