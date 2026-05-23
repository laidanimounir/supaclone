package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "supaclone",
	Short: "Copy any Supabase project to a new account",
	Long: `supaclone — Copy any Supabase project to a new account.

Schema, data, storage, Edge Functions, Auth users, and more —
all migrated with full transparency and resumable checkpoints.

No data leaves your machine.

COMMANDS:
  login      Authenticate with a Supabase account
  accounts   List authenticated accounts
  logout     Remove saved credentials
  preflight  Run pre-migration checks
  dump       Dump schema or data with pg_dump
  sanitize   Clean a schema dump for Supabase restore
  restore    Restore a dump to Supabase via psql
  migrate    Run the interactive migration wizard
  resume     Resume an interrupted migration
  verify     Verify source and destination match
  report     Generate a Markdown migration report
  postconfig Configure timezone after migration

GETTING STARTED:
  1. supaclone login
  2. supaclone migrate

For help on any command: supaclone <command> --help`,
	Version: "0.1.0-alpha",
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
