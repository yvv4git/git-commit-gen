package commands

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/yvv4git/git-commit-gen/internal/application"
)

func SetupGenCommand() *cobra.Command {
	// -LLM06:2025 Excessive Agency: opt-in --dry-run only, no mandatory gate
	// -ASI09:2026 Human-Agent Trust Exploitation: opt-in --dry-run only, no mandatory confirmation
	// -T10 Overwhelming Human in the Loop: opt-in --dry-run only, no mandatory gate
	cmd := &cobra.Command{
		Use:          "gen",
		Short:        "Generate a commit message for the current branch",
		SilenceUsage: true,
		Example: `  # Generate a commit message with the default config
  git-commit-gen gen

  # Generate a commit message and print the result
  git-commit-gen gen --visual
  git-commit-gen gen -v

  # Generate a commit message with another LLM provider
  git-commit-gen gen --provider secondary
  git-commit-gen gen -p secondary

  # Generate a commit message against another base branch
  git-commit-gen gen --base-branch develop
  git-commit-gen gen -b develop

  # Generate a commit message with an explicit config
  git-commit-gen gen --config /path/to/config.toml
  git-commit-gen gen -c /path/to/config.toml`,
		RunE: runGen,
	}

	cmd.Flags().BoolP("visual", "v", false, "print generated commit message")
	cmd.Flags().Bool("dry-run", false, "generate the commit message without rewriting history")
	cmd.Flags().StringP("provider", "p", "", "LLM provider name")
	cmd.Flags().StringP("base-branch", "b", "", "branch to diff against (default: config value, main)")

	return cmd
}

type genFlags struct {
	visual     bool
	dryRun     bool
	provider   string
	baseBranch string
}

func (flags *genFlags) parse(cmd *cobra.Command) error {
	visual, err := cmd.Flags().GetBool("visual")
	if err != nil {
		return fmt.Errorf("get visual flag: %w", err)
	}

	dryRun, err := cmd.Flags().GetBool("dry-run")
	if err != nil {
		return fmt.Errorf("get dry-run flag: %w", err)
	}

	provider, err := cmd.Flags().GetString("provider")
	if err != nil {
		return fmt.Errorf("get provider flag: %w", err)
	}

	baseBranch, err := cmd.Flags().GetString("base-branch")
	if err != nil {
		return fmt.Errorf("get base-branch flag: %w", err)
	}

	flags.visual = visual
	flags.dryRun = dryRun
	flags.provider = provider
	flags.baseBranch = baseBranch

	return nil
}

func runGen(cmd *cobra.Command, _ []string) error {
	var flags genFlags
	if err := flags.parse(cmd); err != nil {
		return err
	}

	configPath, err := cmd.Flags().GetString("config")
	if err != nil {
		return fmt.Errorf("get config flag: %w", err)
	}

	app, err := application.NewGenApplication(cmd.Context(), application.GenOptions{
		ConfigPath: configPath,
		Visual:     flags.visual,
		DryRun:     flags.dryRun,
		Provider:   flags.provider,
		BaseBranch: flags.baseBranch,
	})
	if err != nil {
		return err
	}
	defer app.Shutdown()

	return app.Run()
}
