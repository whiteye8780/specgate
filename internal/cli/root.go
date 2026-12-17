package cli

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime/debug"
	"sort"

	"github.com/spf13/cobra"
	"github.com/whiteye8780/specgate/internal/bundle"
	"github.com/whiteye8780/specgate/internal/config"
	"github.com/whiteye8780/specgate/internal/logging"
	"github.com/whiteye8780/specgate/internal/mock"
	"github.com/whiteye8780/specgate/internal/reporter"
	"github.com/whiteye8780/specgate/internal/rules"
	"github.com/whiteye8780/specgate/internal/specdef"
	"github.com/whiteye8780/specgate/internal/template"
)

// ExitError signals a specific process exit code without printing extra error text.
type ExitError struct {
	Code int
	Msg  string
}

func (e *ExitError) Error() string {
	return e.Msg
}

// Version is overridden at build time via -ldflags.
var Version = "dev"

// NewRootCmd constructs the `specgate` CLI command tree.
func NewRootCmd() *cobra.Command {
	var (
		logLevel  string
		logFormat string
		verbose   bool
		quiet     bool
	)

	root := &cobra.Command{
		Use:           "specgate",
		Version:       Version,
		Short:         "Deterministic specification quality gate CLI",
		Long:          "SpecGate lints Markdown, YAML, OpenAPI/JSON Schema, Gherkin, and Mermaid design specs to prevent UI rework and AI hallucination before coding.",
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			opts, err := logging.Resolve(logging.Options{
				Level:     logLevel,
				Format:    logFormat,
				Verbose:   verbose,
				Quiet:     quiet,
				LevelSet:  cmd.Flags().Changed("log-level"),
				FormatSet: cmd.Flags().Changed("log-format"),
			}, os.Getenv)
			if err != nil {
				return wrapError(ErrKindValidation, err)
			}
			logger, err := logging.New(cmd.ErrOrStderr(), opts)
			if err != nil {
				return wrapError(ErrKindValidation, err)
			}
			cmd.SetContext(logging.WithContext(cmd.Context(), logger))
			logger.Debug("command started", "command", cmd.CommandPath())
			return nil
		},
	}

	root.PersistentFlags().StringVar(&logLevel, "log-level", logging.DefaultLevel, "Log level (error|warn|info|debug)")
	root.PersistentFlags().StringVar(&logFormat, "log-format", logging.DefaultFormat, "Log format (text|json)")
	root.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Enable debug logging")
	root.PersistentFlags().BoolVarP(&quiet, "quiet", "q", false, "Suppress non-essential output and logs")

	root.AddCommand(
		newInitCmd(),
		newNewCmd(),
		newLintCmd(),
		newApproveMockCmd(),
		newBundleCmd(),
		newSyncRulesCmd(),
		newSyncSkillsCmd(),
	)
	return root
}

// Execute runs the CLI and returns the desired process exit code:
// 0 = success, 1 = lint violations, 2 = usage/config/runtime error.
func Execute() int {
	return executeCmd(NewRootCmd())
}

func executeCmd(cmd *cobra.Command) (code int) {
	errOut := cmd.ErrOrStderr()
	defer func() {
		if r := recover(); r != nil {
			logger := logging.FromContext(cmd.Context())
			fmt.Fprintf(errOut, "error: internal panic: %v\n", r)
			verboseFlag, _ := cmd.Flags().GetBool("verbose")
			if verboseFlag || logger.Enabled(cmd.Context(), slog.LevelDebug) {
				fmt.Fprintf(errOut, "%s\n", debug.Stack())
			}
			code = 2
		}
	}()

	if err := cmd.Execute(); err != nil {
		var exitErr *ExitError
		if errors.As(err, &exitErr) {
			if exitErr.Msg != "" {
				fmt.Fprintln(errOut, exitErr.Msg)
			}
			return exitErr.Code
		}
		logging.FromContext(cmd.Context()).Debug("command failed", "error", err)
		fmt.Fprintf(errOut, "error: %v\n", err)
		return 2
	}
	return 0
}

func isQuiet(cmd *cobra.Command) bool {
	q, _ := cmd.Flags().GetBool("quiet")
	return q
}

func findAndLoadConfig(cmd *cobra.Command, startDir string) (*config.Config, string, error) {
	logger := logging.FromContext(cmd.Context())
	cfg, rootDir, err := config.FindAndLoad(startDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			logger.Debug("config not found, using defaults", "search_start", startDir)
			return cfg, rootDir, err
		}
		logger.Debug("config load failed", "search_start", startDir, "error", err)
		return nil, "", wrapError(ErrKindConfig, err)
	}
	logger.Debug("config loaded", "root_dir", rootDir, "profile", cfg.Profile, "specs_dir", cfg.SpecsDir)
	return cfg, rootDir, nil
}

func newInitCmd() *cobra.Command {
	var (
		profile string
		ui      string
		force   bool
	)
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Initialize specgate.yaml and specs/00_architecture/ templates",
		RunE: func(cmd *cobra.Command, args []string) error {
			if !specdef.ContainsString(specdef.AllowedProfiles, profile) {
				return validationErrorf("invalid --profile %q (allowed: lite, standard)", profile)
			}
			if !specdef.ContainsString(specdef.AllowedUI, ui) {
				return validationErrorf("invalid --ui %q (allowed: shadcn, mui, tailwind, custom)", ui)
			}
			cwd, err := os.Getwd()
			if err != nil {
				return wrapError(ErrKindIO, err)
			}
			res, err := template.InitProject(template.InitOptions{
				RootDir: cwd,
				Profile: profile,
				UI:      ui,
				Force:   force,
			})
			if err != nil {
				return wrapError(ErrKindIO, err)
			}
			sort.Strings(res.Created)
			sort.Strings(res.Skipped)
			if !isQuiet(cmd) {
				for _, p := range res.Created {
					rel, _ := filepath.Rel(cwd, p)
					fmt.Fprintf(cmd.OutOrStdout(), "created: %s\n", filepath.ToSlash(rel))
				}
				for _, p := range res.Skipped {
					rel, _ := filepath.Rel(cwd, p)
					fmt.Fprintf(cmd.OutOrStdout(), "skipped (exists, use --force to overwrite): %s\n", filepath.ToSlash(rel))
				}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&profile, "profile", specdef.DefaultProfile, "Spec profile (lite|standard)")
	cmd.Flags().StringVar(&ui, "ui", specdef.DefaultUI, "UI component convention (shadcn|mui|tailwind|custom)")
	cmd.Flags().BoolVar(&force, "force", false, "Overwrite existing files")
	return cmd
}

func newNewCmd() *cobra.Command {
	var (
		profile      string
		noStateTable bool
		force        bool
	)
	cmd := &cobra.Command{
		Use:   "new <slug>",
		Short: "Create a new feature specification slice under specs/features/<slug>/",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			slug := args[0]
			if err := specdef.ValidateSlug(slug); err != nil {
				return wrapError(ErrKindValidation, err)
			}
			cwd, err := os.Getwd()
			if err != nil {
				return wrapError(ErrKindIO, err)
			}
			cfg, rootDir, cfgErr := findAndLoadConfig(cmd, cwd)
			if cfgErr != nil && !errors.Is(cfgErr, os.ErrNotExist) {
				return cfgErr
			}

			effectiveProfile := profile
			if !cmd.Flags().Changed("profile") {
				effectiveProfile = cfg.Profile
			}
			if !specdef.ContainsString(specdef.AllowedProfiles, effectiveProfile) {
				return validationErrorf("invalid --profile %q (allowed: lite, standard)", effectiveProfile)
			}

			specsDir := filepath.Join(rootDir, cfg.SpecsDir)
			res, err := template.CreateFeature(template.NewFeatureOptions{
				SpecsDir:     specsDir,
				Slug:         slug,
				Profile:      effectiveProfile,
				NoStateTable: noStateTable,
				UIStates:     cfg.UIStates,
				Force:        force,
			})
			if err != nil {
				return wrapError(ErrKindIO, err)
			}
			sort.Strings(res.Created)
			sort.Strings(res.Skipped)
			if !isQuiet(cmd) {
				for _, p := range res.Created {
					rel, _ := filepath.Rel(cwd, p)
					fmt.Fprintf(cmd.OutOrStdout(), "created: %s\n", filepath.ToSlash(rel))
				}
				for _, p := range res.Skipped {
					rel, _ := filepath.Rel(cwd, p)
					fmt.Fprintf(cmd.OutOrStdout(), "skipped (exists, use --force to overwrite): %s\n", filepath.ToSlash(rel))
				}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&profile, "profile", specdef.DefaultProfile, "Spec profile (lite|standard)")
	cmd.Flags().BoolVar(&noStateTable, "no-state-table", false, "Omit state transition table from spec.md")
	cmd.Flags().BoolVar(&force, "force", false, "Overwrite existing files")
	return cmd
}

func newLintCmd() *cobra.Command {
	var (
		stage  string
		strict bool
		format string
	)
	cmd := &cobra.Command{
		Use:   "lint [target]",
		Short: "Lint specification files against SpecGate rules",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}

			var targetPath string
			searchStart := cwd
			if len(args) == 1 {
				targetPath, err = filepath.Abs(args[0])
				if err != nil {
					return err
				}
				if info, statErr := os.Stat(targetPath); statErr == nil && info.IsDir() {
					searchStart = targetPath
				} else {
					searchStart = filepath.Dir(targetPath)
				}
			}

			cfg, rootDir, cfgErr := findAndLoadConfig(cmd, searchStart)
			if cfgErr != nil && !errors.Is(cfgErr, os.ErrNotExist) {
				return cfgErr
			}
			if errors.Is(cfgErr, os.ErrNotExist) {
				// Also try cwd if targetPath was outside.
				if c2, r2, e2 := findAndLoadConfig(cmd, cwd); e2 == nil {
					cfg, rootDir = c2, r2
				}
			}

			if targetPath == "" {
				targetPath = filepath.Join(rootDir, cfg.SpecsDir)
			}

			// If targetPath itself contains specgate.yaml and specs/, resolve to its specs_dir.
			if info, statErr := os.Stat(targetPath); statErr == nil && info.IsDir() {
				if _, e := os.Stat(filepath.Join(targetPath, specdef.ConfigFileName)); e == nil {
					if localCfg, e := config.Load(filepath.Join(targetPath, specdef.ConfigFileName)); e == nil {
						cfg = localCfg
						rootDir = targetPath
						targetPath = filepath.Join(targetPath, cfg.SpecsDir)
					}
				}
			}

			diags, err := rules.LintWithLogger(cfg, rootDir, targetPath, stage, logging.FromContext(cmd.Context()))
			if err != nil {
				return err
			}

			if err := reporter.FormatWithVersion(cmd.OutOrStdout(), format, Version, diags); err != nil {
				return err
			}

			failed := false
			for _, d := range diags {
				if d.Severity == specdef.SeverityError || (strict && d.Severity == specdef.SeverityWarn) {
					failed = true
					break
				}
			}
			if failed {
				return &ExitError{Code: 1}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&stage, "stage", specdef.StageSpec, "Validation stage (spec|mock|dev)")
	cmd.Flags().BoolVar(&strict, "strict", false, "Treat warnings as errors (exit code 1)")
	cmd.Flags().StringVar(&format, "format", "text", "Output format (text|json|sarif)")
	return cmd
}

func newApproveMockCmd() *cobra.Command {
	var note string
	cmd := &cobra.Command{
		Use:   "approve-mock <slug>",
		Short: "Record UI mock approval and SHA-256 hash into mock-approved.yaml",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			slug := args[0]
			if err := specdef.ValidateSlug(slug); err != nil {
				return wrapError(ErrKindValidation, err)
			}
			cwd, err := os.Getwd()
			if err != nil {
				return wrapError(ErrKindIO, err)
			}
			cfg, rootDir, cfgErr := findAndLoadConfig(cmd, cwd)
			if cfgErr != nil && !errors.Is(cfgErr, os.ErrNotExist) {
				return cfgErr
			}

			featureDir := filepath.Join(rootDir, cfg.SpecsDir, specdef.FeaturesDirName, slug)
			approval, uiFile, err := mock.ApproveFeature(featureDir, note)
			if err != nil {
				return err
			}
			if !isQuiet(cmd) {
				relUI, _ := filepath.Rel(rootDir, uiFile)
				fmt.Fprintf(cmd.OutOrStdout(), "approved: %s\nui_file: %s\nui_sha256: %s\napproved_at: %s\n",
					slug, filepath.ToSlash(relUI), approval.UISHA256, approval.ApprovedAt)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&note, "note", "", "Optional approval note")
	return cmd
}

func newBundleCmd() *cobra.Command {
	var (
		outPath    string
		showTokens bool
	)
	cmd := &cobra.Command{
		Use:   "bundle <slug>",
		Short: "Bundle architecture summary and feature specs into one Markdown context for AI agents",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			slug := args[0]
			if err := specdef.ValidateSlug(slug); err != nil {
				return err
			}
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			cfg, rootDir, cfgErr := findAndLoadConfig(cmd, cwd)
			if cfgErr != nil && !errors.Is(cfgErr, os.ErrNotExist) {
				return cfgErr
			}
			specsDir := filepath.Join(rootDir, cfg.SpecsDir)
			res, err := bundle.Build(specsDir, slug)
			if err != nil {
				return err
			}
			if outPath != "" {
				if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
					return wrapError(ErrKindIO, err)
				}
				if err := os.WriteFile(outPath, []byte(res.Content), 0o644); err != nil {
					return wrapError(ErrKindIO, err)
				}
			} else {
				fmt.Fprint(cmd.OutOrStdout(), res.Content)
			}
			if showTokens && !isQuiet(cmd) {
				fmt.Fprintf(cmd.ErrOrStderr(), "bundle: %d file(s), %d chars, ~%d tokens\n",
					len(res.Files), res.Chars, res.ApproxTokens)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&outPath, "out", "", "Write bundled Markdown to file path instead of stdout")
	cmd.Flags().BoolVar(&showTokens, "tokens", false, "Print approximate character and token counts to stderr")
	return cmd
}

func newSyncRulesCmd() *cobra.Command {
	var (
		target     string
		withSkills bool
	)
	cmd := &cobra.Command{
		Use:   "sync-rules",
		Short: "Generate or update AI agent rule files (GEMINI.md, AGENTS.md, CLAUDE.md, .cursor/rules/specgate.mdc)",
		RunE: func(cmd *cobra.Command, args []string) error {
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			_, rootDir, cfgErr := findAndLoadConfig(cmd, cwd)
			if cfgErr != nil && !errors.Is(cfgErr, os.ErrNotExist) {
				return cfgErr
			}
			updated, err := template.SyncRules(rootDir, target)
			if err != nil {
				return err
			}
			if !isQuiet(cmd) {
				for _, p := range updated {
					fmt.Fprintf(cmd.OutOrStdout(), "synced: %s\n", p)
				}
			}
			if withSkills {
				syncedSkills, err := template.SyncSkills(rootDir, target)
				if err != nil {
					return err
				}
				if !isQuiet(cmd) {
					for _, p := range syncedSkills {
						fmt.Fprintf(cmd.OutOrStdout(), "synced: %s\n", p)
					}
				}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&target, "target", "all", "Target agent rule file (gemini|agents|claude|cursor|all)")
	cmd.Flags().BoolVar(&withSkills, "with-skills", false, "Also sync embedded specgate-workflow SKILL.md for the selected target(s)")
	return cmd
}

func newSyncSkillsCmd() *cobra.Command {
	var target string
	cmd := &cobra.Command{
		Use:   "sync-skills",
		Short: "Generate or update embedded SpecGate workflow skill files (SKILL.md) for AI agents",
		RunE: func(cmd *cobra.Command, args []string) error {
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			_, rootDir, cfgErr := findAndLoadConfig(cmd, cwd)
			if cfgErr != nil && !errors.Is(cfgErr, os.ErrNotExist) {
				return cfgErr
			}
			updated, err := template.SyncSkills(rootDir, target)
			if err != nil {
				return err
			}
			if !isQuiet(cmd) {
				for _, p := range updated {
					fmt.Fprintf(cmd.OutOrStdout(), "synced: %s\n", p)
				}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&target, "target", "all", "Target agent skill directory (gemini|agents|claude|cursor|all)")
	return cmd
}
