package logging

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"strings"
)

const (
	DefaultLevel  = "warn"
	DefaultFormat = "text"

	EnvLogLevel  = "SPECGATE_LOG_LEVEL"
	EnvLogFormat = "SPECGATE_LOG_FORMAT"
)

// Options configures logger initialization and CLI output verbosity.
type Options struct {
	Level     string
	Format    string
	Verbose   bool
	Quiet     bool
	LevelSet  bool
	FormatSet bool
}

type contextKey struct{}

type discardHandler struct{}

func (discardHandler) Enabled(context.Context, slog.Level) bool  { return false }
func (discardHandler) Handle(context.Context, slog.Record) error { return nil }
func (h discardHandler) WithAttrs([]slog.Attr) slog.Handler      { return h }
func (h discardHandler) WithGroup(string) slog.Handler           { return h }

// Discard returns a logger that drops all records.
func Discard() *slog.Logger {
	return slog.New(discardHandler{})
}

// Resolve merges CLI flags, environment variables, and defaults, then validates the result.
func Resolve(opts Options, getenv func(string) string) (Options, error) {
	if opts.Verbose && opts.Quiet {
		return Options{}, fmt.Errorf("cannot use --verbose and --quiet together")
	}

	if getenv == nil {
		getenv = func(string) string { return "" }
	}

	level := opts.Level
	if !opts.LevelSet {
		if env := strings.TrimSpace(getenv(EnvLogLevel)); env != "" {
			level = env
		} else {
			level = DefaultLevel
		}
	}
	if opts.Verbose {
		level = "debug"
	}
	level = strings.ToLower(strings.TrimSpace(level))
	if _, err := parseLevel(level); err != nil {
		return Options{}, err
	}

	format := opts.Format
	if !opts.FormatSet {
		if env := strings.TrimSpace(getenv(EnvLogFormat)); env != "" {
			format = env
		} else {
			format = DefaultFormat
		}
	}
	format = strings.ToLower(strings.TrimSpace(format))
	if format != "text" && format != "json" {
		return Options{}, fmt.Errorf("invalid log format %q (allowed: text, json)", format)
	}

	return Options{
		Level:     level,
		Format:    format,
		Verbose:   opts.Verbose,
		Quiet:     opts.Quiet,
		LevelSet:  opts.LevelSet,
		FormatSet: opts.FormatSet,
	}, nil
}

// New constructs a slog.Logger writing to w according to opts.
func New(w io.Writer, opts Options) (*slog.Logger, error) {
	if opts.Quiet {
		return Discard(), nil
	}
	if w == nil {
		w = io.Discard
	}
	lvl, err := parseLevel(opts.Level)
	if err != nil {
		return nil, err
	}
	handlerOpts := &slog.HandlerOptions{Level: lvl}
	switch strings.ToLower(strings.TrimSpace(opts.Format)) {
	case "", "text":
		return slog.New(slog.NewTextHandler(w, handlerOpts)), nil
	case "json":
		return slog.New(slog.NewJSONHandler(w, handlerOpts)), nil
	default:
		return nil, fmt.Errorf("invalid log format %q (allowed: text, json)", opts.Format)
	}
}

// WithContext returns a child context carrying logger.
func WithContext(ctx context.Context, logger *slog.Logger) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	if logger == nil {
		logger = Discard()
	}
	return context.WithValue(ctx, contextKey{}, logger)
}

// FromContext returns the logger stored in ctx, or a discard logger if none is set.
func FromContext(ctx context.Context) *slog.Logger {
	if ctx == nil {
		return Discard()
	}
	if l, ok := ctx.Value(contextKey{}).(*slog.Logger); ok && l != nil {
		return l
	}
	return Discard()
}

func parseLevel(s string) (slog.Level, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "error":
		return slog.LevelError, nil
	case "warn", "":
		return slog.LevelWarn, nil
	case "info":
		return slog.LevelInfo, nil
	case "debug":
		return slog.LevelDebug, nil
	default:
		return 0, fmt.Errorf("invalid log level %q (allowed: error, warn, info, debug)", s)
	}
}
