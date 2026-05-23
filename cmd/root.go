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

No data leaves your machine.`,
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
