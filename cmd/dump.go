package cmd

import (
	"fmt"

	"github.com/mounir/supaclone/internal/pg"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

var (
	dumpHost     string
	dumpPort     string
	dumpUser     string
	dumpDatabase string
	dumpPassword string
	dumpSchema   string

	dumpSchemaOnly bool
	dumpDataOnly   bool
	dumpNoOwner    bool
	dumpNoPrivileges bool

	dumpOutput    string
	dumpSourceRef string

	dumpBold = lipgloss.NewStyle().Bold(true)
)

var dumpCmd = &cobra.Command{
	Use:   "dump",
	Short: "Dump schema or data from a Supabase project using pg_dump",
	Long: `Dump the schema or data from a Supabase project using pg_dump.

Connects via the Session Pooler (IPv4) to avoid IPv6 connectivity issues.
Supports schema-only, data-only, or combined dumps with full control over
pg_dump flags.`,
	Example: `  supaclone dump --schema-only --host aws-us-west-1.pooler.supabase.com --user postgres.abcdef --output schema.sql
  supaclone dump --data-only --output data.sql --host ... --user ...
  supaclone dump --source-ref abcdef --schema-only`,
	RunE: runDump,
}

func init() {
	rootCmd.AddCommand(dumpCmd)

	dumpCmd.Flags().StringVarP(&dumpHost, "host", "H", "", "Database host (Session Pooler)")
	dumpCmd.Flags().StringVarP(&dumpPort, "port", "P", "5432", "Database port")
	dumpCmd.Flags().StringVarP(&dumpUser, "user", "U", "", "Database user (postgres.REF)")
	dumpCmd.Flags().StringVarP(&dumpDatabase, "database", "d", "postgres", "Database name")
	dumpCmd.Flags().StringVarP(&dumpPassword, "password", "W", "", "Database password (prefer PGPASSWORD env var)")
	dumpCmd.Flags().StringVar(&dumpSchema, "schema", "public", "Schema name to dump")

	dumpCmd.Flags().BoolVar(&dumpSchemaOnly, "schema-only", false, "Dump only the schema (structure)")
	dumpCmd.Flags().BoolVar(&dumpDataOnly, "data-only", false, "Dump only the data")
	dumpCmd.Flags().BoolVar(&dumpNoOwner, "no-owner", true, "Omit ownership commands")
	dumpCmd.Flags().BoolVar(&dumpNoPrivileges, "no-privileges", true, "Omit privilege commands")

	dumpCmd.Flags().StringVarP(&dumpOutput, "output", "o", "", "Output file path (required)")
	dumpCmd.Flags().StringVar(&dumpSourceRef, "source-ref", "", "Source project reference")
}

func runDump(cmd *cobra.Command, args []string) error {
	if dumpOutput == "" {
		return fmt.Errorf("--output flag is required")
	}

	if dumpHost == "" {
		return fmt.Errorf("--host flag is required (use the Session Pooler host)")
	}

	if dumpUser == "" {
		return fmt.Errorf("--user flag is required (e.g., postgres.PROJECT_REF)")
	}

	opts := pg.DumpOptions{
		Host:         dumpHost,
		Port:         dumpPort,
		User:         dumpUser,
		Database:     dumpDatabase,
		Password:     dumpPassword,
		Schema:       dumpSchema,
		SchemaOnly:   dumpSchemaOnly,
		DataOnly:     dumpDataOnly,
		NoOwner:      dumpNoOwner,
		NoPrivileges: dumpNoPrivileges,
		OutputFile:   dumpOutput,
	}

	dumpType := "schema + data"
	if opts.SchemaOnly {
		dumpType = "schema only"
	} else if opts.DataOnly {
		dumpType = "data only"
	}

	fmt.Println("")
	fmt.Println(dumpBold.Render(fmt.Sprintf("Dumping %s from %s", dumpType, opts.Host)))
	fmt.Println(dimStyle.Render(fmt.Sprintf("  User: %s  Database: %s  Schema: %s", opts.User, opts.Database, opts.Schema)))
	fmt.Println("")

	result, err := pg.RunDump(opts)
	if err != nil {
		return err
	}

	fmt.Printf("  %s %s — %s\n", successStyle.Render("✓"), dumpBold.Render(result.File), dimStyle.Render(formatBytes(result.SizeBytes)))
	fmt.Printf("  %s %s\n", successStyle.Render("✓"), result.Summary())
	fmt.Println("")

	return nil
}

func formatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
