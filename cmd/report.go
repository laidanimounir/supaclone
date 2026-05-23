package cmd

import (
	"fmt"
	"time"

	"github.com/mounir/supaclone/internal/checkpoint"
	"github.com/mounir/supaclone/internal/report"

	"github.com/spf13/cobra"
)

var (
	reportStateFile  string
	reportOutputFile string
	reportDestURL    string
)

var reportCmd = &cobra.Command{
	Use:   "report",
	Short: "Generate a Markdown migration report",
	Long: `Generate a detailed Markdown report from the last migration run.

The report includes a summary, what was migrated, what needs manual
follow-up, and row count verification tables.`,
	Example: `  supaclone report
  supaclone report --output migration-report.md
  supaclone report --state-file .supaclone-state.json --output report.md`,
	RunE: runReport,
}

func init() {
	rootCmd.AddCommand(reportCmd)
	reportCmd.Flags().StringVar(&reportStateFile, "state-file", ".supaclone-state.json", "Path to the state file")
	reportCmd.Flags().StringVarP(&reportOutputFile, "output", "o", "", "Output Markdown file path (prints to stdout if empty)")
	reportCmd.Flags().StringVar(&reportDestURL, "dest-url", "", "Destination project URL for auth recovery links")
}

func runReport(cmd *cobra.Command, args []string) error {
	stateFile := reportStateFile
	if stateFile == "" {
		stateFile = ".supaclone-state.json"
	}

	state, err := checkpoint.LoadState(stateFile)
	if err != nil {
		return err
	}

	r := report.GenerateFromState(state, reportDestURL)

	if reportOutputFile == "" {
		reportOutputFile = fmt.Sprintf("migration-report-%s.md", time.Now().Format("2006-01-02"))
	}

	if err := r.WriteMarkdown(reportOutputFile); err != nil {
		return err
	}

	fmt.Println("")
	fmt.Printf("  %s Report saved → %s\n", successStyle.Render("✓"), dumpBold.Render(reportOutputFile))
	fmt.Printf("  %s Source: %s → Destination: %s\n", dimStyle.Render("  "), r.SourceProject, r.DestProject)
	fmt.Printf("  %s Duration: %s\n", dimStyle.Render("  "), r.Duration.Round(time.Second))
	fmt.Printf("  %s Status: %s\n", dimStyle.Render("  "), r.Status)
	fmt.Println("")

	return err
}
