package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/fatih/color"
	"github.com/oscarala/git-leak-check/internal/github"
	"github.com/oscarala/git-leak-check/internal/output"
	"github.com/spf13/cobra"
)

var (
	flagToken          string
	flagCommitsPerRepo int
	flagIncludeForks   bool
	flagJSON           bool
	flagWorkers        int
)

var rootCmd = &cobra.Command{
	Use:   "git-leak-check <github-username>",
	Short: "Check a GitHub user's commit history for exposed e-mail addresses",
	Long: `git-leak-check scans the public commit history of a GitHub user and
reports any e-mail addresses that could reveal private information.

It classifies every address as:
  safe     — GitHub noreply address (nothing exposed)
  leaked   — well-known private provider (gmail, protonmail, …)
  info     — other domain (corporate, custom, unknown)

Supply a Personal Access Token (--token or $GITHUB_TOKEN) to raise
the rate limit from 60 to 5 000 requests per hour.`,
	Args:              cobra.ExactArgs(1),
	RunE:              run,
	SilenceUsage:      true,
	SilenceErrors:     true,
	DisableAutoGenTag: true,
}

// Execute is the entry point called from main.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		color.New(color.FgRed).Fprintf(os.Stderr, "\nError: %v\n\n", err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().StringVar(&flagToken, "token", "", "GitHub Personal Access Token (or set $GITHUB_TOKEN)")
	rootCmd.Flags().IntVar(&flagCommitsPerRepo, "commits-per-repo", 30, "Maximum commits to inspect per repository")
	rootCmd.Flags().BoolVar(&flagIncludeForks, "include-forks", false, "Include forked repositories")
	rootCmd.Flags().BoolVar(&flagJSON, "json", false, "Output results as JSON")
	rootCmd.Flags().IntVar(&flagWorkers, "workers", 5, "Number of parallel repository workers")
}

func run(cmd *cobra.Command, args []string) error {
	username := args[0]

	// Prefer env variable, flag takes precedence if set.
	token := os.Getenv("GITHUB_TOKEN")
	if flagToken != "" {
		token = flagToken
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	client := github.NewClient(token)

	// Validate user exists before scanning.
	if !flagJSON {
		output.PrintBanner(username)
	}

	if _, err := client.GetUser(ctx, username); err != nil {
		return fmt.Errorf("user %q not found on GitHub", username)
	}

	opts := github.ScanOptions{
		Username:       username,
		CommitsPerRepo: flagCommitsPerRepo,
		IncludeForks:   flagIncludeForks,
		Workers:        flagWorkers,
	}

	if !flagJSON {
		opts.OnProgress = func(repo string, done, total int) {
			output.PrintProgress(repo, done, total)
		}
	}

	result, err := client.Scan(ctx, opts)
	if err != nil {
		return err
	}

	if flagJSON {
		return output.PrintJSON(os.Stdout, result)
	}

	output.PrintResults(os.Stdout, result)
	return nil
}
