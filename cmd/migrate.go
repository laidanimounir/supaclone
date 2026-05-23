package cmd

import (
	"fmt"
	"os"

	"github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mounir/supaclone/ui"
	"github.com/spf13/cobra"
)

var (
	migrateDryRun     bool
	migrateSchemaOnly bool
	migrateSource     string
	migrateDest       string
	migrateYes        bool
	migrateSkip       []string
)

var migrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Run the full interactive migration wizard",
	Long: `Run the full migration wizard to copy a Supabase project.

The interactive wizard guides you through:
  1. Selecting source and destination projects
  2. Running preflight checks
  3. Dumping, sanitizing, and restoring schema + data
  4. Migrating assets (Storage, Edge Functions, Auth)
  5. Post-configuration and verification
  6. Generating a detailed migration report

For non-interactive (CI/CD) use, pass --source, --dest, and --yes flags.`,
	Example: `  supaclone migrate
  supaclone migrate --source abcdef --dest ghijkl --yes
  supaclone migrate --dry-run
  supaclone migrate --schema-only
  supaclone migrate --skip storage`,
	RunE: runMigrate,
}

func init() {
	rootCmd.AddCommand(migrateCmd)

	migrateCmd.Flags().BoolVar(&migrateDryRun, "dry-run", false, "Simulate without writing changes")
	migrateCmd.Flags().BoolVar(&migrateSchemaOnly, "schema-only", false, "Skip data migration")
	migrateCmd.Flags().StringVar(&migrateSource, "source", "", "Source project reference (non-interactive mode)")
	migrateCmd.Flags().StringVar(&migrateDest, "dest", "", "Destination project reference (non-interactive mode)")
	migrateCmd.Flags().BoolVarP(&migrateYes, "yes", "y", false, "Skip confirmation prompt (non-interactive)")
	migrateCmd.Flags().StringArrayVar(&migrateSkip, "skip", nil, "Skip specific components (storage, functions, auth)")
}

func runMigrate(cmd *cobra.Command, args []string) error {
	nonInteractive := migrateSource != "" && migrateDest != "" && migrateYes

	if nonInteractive {
		fmt.Println("")
		fmt.Println(boldStyle.Render("Non-interactive migration"))
		fmt.Println(dimStyle.Render(fmt.Sprintf("  Source: %s → Destination: %s", migrateSource, migrateDest)))
		fmt.Println("")

		msg := "y"
		if msg != "y" {
			fmt.Println("Migration cancelled.")
			return nil
		}

		fmt.Printf("  %s Migration would proceed in non-interactive mode.\n", infoStyle)
		fmt.Println(dimStyle.Render("   (Full non-interactive pipeline coming in v0.2)"))
		fmt.Println("")
		return nil
	}

	model := ui.NewModel(migrateDryRun, migrateSchemaOnly)
	p := tea.NewProgram(model, tea.WithAltScreen())

	m, err := p.Run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error running TUI: %v\n", err)
		return err
	}

	finalModel := m.(ui.Model)

	if finalModel.Quitting && finalModel.Screen == ui.ScreenWelcome {
		return nil
	}

	if finalModel.SourceProject != "" && finalModel.DestProject != "" {
		fmt.Println("")
		fmt.Println(boldStyle.Render("Migration Summary"))
		fmt.Println(dimStyle.Render(fmt.Sprintf("  Source:      %s", finalModel.SourceProject)))
		fmt.Println(dimStyle.Render(fmt.Sprintf("  Destination: %s", finalModel.DestProject)))
		fmt.Println(dimStyle.Render(fmt.Sprintf("  Mode:        %s", migrationModeStr(migrateDryRun, migrateSchemaOnly))))
		fmt.Println("")
	}

	return nil
}

var boldStyle = lipgloss.NewStyle().Bold(true)

func migrationModeStr(dryRun, schemaOnly bool) string {
	if dryRun {
		return "dry-run"
	}
	if schemaOnly {
		return "schema-only"
	}
	return "full"
}
