package cmd

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
	"github.com/mounir/supaclone/internal/sanitize"
	"github.com/spf13/cobra"
)

var (
	sanitizeInput  string
	sanitizeOutput string
	sanitizeConfig string
)

var sanitizeCmd = &cobra.Command{
	Use:   "sanitize",
	Short: "Sanitize a schema dump to be compatible with Supabase restore",
	Long: `Remove lines from a pg_dump schema output that would cause errors
when restoring to a fresh Supabase project.

Patterns are loaded from config/sanitize-patterns.yaml and can be
updated without recompiling the tool.`,
	Example: `  supaclone sanitize --input schema.sql --output schema_clean.sql
  supaclone sanitize --input schema.sql --output clean.sql --config custom-patterns.yaml`,
	RunE: runSanitize,
}

func init() {
	rootCmd.AddCommand(sanitizeCmd)
	sanitizeCmd.Flags().StringVarP(&sanitizeInput, "input", "i", "", "Input schema dump file (required)")
	sanitizeCmd.Flags().StringVarP(&sanitizeOutput, "output", "o", "schema_clean.sql", "Output sanitized file")
	sanitizeCmd.Flags().StringVarP(&sanitizeConfig, "config", "c", "", "Sanitize patterns config file (default: config/sanitize-patterns.yaml)")
}

func runSanitize(cmd *cobra.Command, args []string) error {
	if sanitizeInput == "" {
		return fmt.Errorf("--input flag is required")
	}

	var patterns *sanitize.PatternsConfig
	var err error

	if sanitizeConfig != "" {
		patterns, err = sanitize.LoadPatterns(sanitizeConfig)
	} else {
		patterns, err = sanitize.LoadDefaultPatterns()
	}

	if err != nil {
		return fmt.Errorf("cannot load sanitize patterns: %w", err)
	}

	fmt.Println("")
	fmt.Println(dumpBold.Render("Sanitizing schema dump"))
	fmt.Println(dimStyle.Render(fmt.Sprintf("  Patterns loaded: %d rules", len(patterns.RemoveLines))))
	fmt.Println("")

	result, err := sanitize.SanitizeSchema(sanitizeInput, sanitizeOutput, patterns)
	if err != nil {
		return err
	}

	fmt.Printf("  %s Input:  %s (%d lines)\n", successStyle.Render("✓"), result.InputFile, result.InputLines)
	fmt.Printf("  %s Output: %s (%d lines)\n", successStyle.Render("✓"), result.OutputFile, result.OutputLines)

	removed := result.InputLines - result.OutputLines
	if removed > 0 {
		fmt.Printf("  %s Removed %d line(s):\n", successStyle.Render("✓"), removed)
		for _, r := range result.Removed {
			symbol := lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Render("  -")
			fmt.Printf("    %s Line %d: %s\n", symbol, r.LineNumber, dimStyle.Render(r.Reason))
		}
	}

	fmt.Println("")

	return nil
}
