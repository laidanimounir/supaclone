package cmd

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
	"github.com/mounir/supaclone/internal/pg"
	"github.com/spf13/cobra"
)

var (
	restoreHost     string
	restorePort     string
	restoreUser     string
	restoreDatabase string
	restorePassword string

	restoreInput             string
	restoreSingleTx          bool
	restoreOnErrorStop       bool
	restoreUseReplicationRole bool

	restoreDestRef string
)

var restoreCmd = &cobra.Command{
	Use:   "restore",
	Short: "Restore a dump file to a Supabase project via psql",
	Long: `Restore a schema or data dump to a Supabase project using psql.

Uses --single-transaction by default for data restores to ensure
atomicity. Uses session_replication_role = replica to safely bypass
trigger checks during data restore.`,
	Example: `  supaclone restore --input schema_clean.sql --host aws-us-west-1.pooler.supabase.com --user postgres.abcdef
  supaclone restore --input data_final.sql --single-transaction --replication-role --host ... --user ...
  supaclone restore --dest-ref abcdef --input schema_clean.sql`,
	RunE: runRestore,
}

func init() {
	rootCmd.AddCommand(restoreCmd)

	restoreCmd.Flags().StringVarP(&restoreHost, "host", "H", "", "Database host (Session Pooler)")
	restoreCmd.Flags().StringVarP(&restorePort, "port", "P", "5432", "Database port")
	restoreCmd.Flags().StringVarP(&restoreUser, "user", "U", "", "Database user (postgres.REF)")
	restoreCmd.Flags().StringVarP(&restoreDatabase, "database", "d", "postgres", "Database name")
	restoreCmd.Flags().StringVarP(&restorePassword, "password", "W", "", "Database password (prefer PGPASSWORD env var)")

	restoreCmd.Flags().StringVarP(&restoreInput, "input", "i", "", "Input SQL file to restore (required)")
	restoreCmd.Flags().BoolVar(&restoreSingleTx, "single-transaction", true, "Wrap restore in a single transaction")
	restoreCmd.Flags().BoolVarP(&restoreOnErrorStop, "on-error-stop", "e", true, "Stop on first error")
	restoreCmd.Flags().BoolVar(&restoreUseReplicationRole, "replication-role", false, "Use session_replication_role = replica (for data)")

	restoreCmd.Flags().StringVar(&restoreDestRef, "dest-ref", "", "Destination project reference")
}

func runRestore(cmd *cobra.Command, args []string) error {
	if restoreInput == "" {
		return fmt.Errorf("--input flag is required")
	}

	if restoreHost == "" {
		return fmt.Errorf("--host flag is required (use the Session Pooler host)")
	}

	if restoreUser == "" {
		return fmt.Errorf("--user flag is required (e.g., postgres.PROJECT_REF)")
	}

	opts := pg.RestoreOptions{
		Host:                restoreHost,
		Port:                restorePort,
		User:                restoreUser,
		Database:            restoreDatabase,
		Password:            restorePassword,
		InputFile:           restoreInput,
		SingleTransaction:   restoreSingleTx,
		OnErrorStop:         restoreOnErrorStop,
		UseReplicationRole:  restoreUseReplicationRole,
	}

	fmt.Println("")
	fmt.Println(dumpBold.Render(fmt.Sprintf("Restoring %s to %s", opts.InputFile, opts.Host)))
	fmt.Println(dimStyle.Render(fmt.Sprintf("  User: %s  Database: %s  SingleTx: %v  ReplicaRole: %v",
		opts.User, opts.Database, opts.SingleTransaction, opts.UseReplicationRole)))
	fmt.Println("")

	result, err := pg.RunRestore(opts)
	if err != nil {
		fmt.Printf("  %s Restore completed with errors\n", warnStyle)
		if result != nil && result.Output != "" {
			fmt.Println(dimStyle.Render(result.Output))
		}
		return err
	}

	if result.Summary() != "" {
		fmt.Printf("  %s %s\n", successStyle.Render("✓"), result.Summary())
	}

	statusSymbol := successStyle
	if !result.Success {
		statusSymbol = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
	}

	fmt.Printf("  %s %s\n", statusSymbol.Render("✓"), dumpBold.Render("Restore complete"))
	fmt.Println("")

	return nil
}
