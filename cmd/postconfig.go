package cmd

import (
	"fmt"

	"github.com/mounir/supaclone/internal/pg"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

var (
	tzHost     string
	tzUser     string
	tzPassword string
	tzTimezone string
)

var postConfigCmd = &cobra.Command{
	Use:   "postconfig",
	Short: "Configure timezone and post-migration settings on the destination",
	Long: `Apply post-migration configuration to the destination project.

Current operations:
  - Set timezone on the database and all Supabase roles
    (postgres, authenticator, anon, authenticated, service_role)

This ensures that all connections, including pooled ones, use
the correct timezone.`,
	Example: `  supaclone postconfig --host aws-us-west-1.pooler.supabase.com --user postgres.abcdef --timezone Africa/Algiers
  supaclone postconfig --timezone UTC`,
	RunE: runPostConfig,
}

func init() {
	rootCmd.AddCommand(postConfigCmd)

	postConfigCmd.Flags().StringVarP(&tzHost, "host", "H", "", "Database host (Session Pooler)")
	postConfigCmd.Flags().StringVarP(&tzUser, "user", "U", "", "Database user (postgres.REF)")
	postConfigCmd.Flags().StringVarP(&tzPassword, "password", "W", "", "Database password")
	postConfigCmd.Flags().StringVarP(&tzTimezone, "timezone", "t", "", "Timezone (e.g., Africa/Algiers, UTC, America/New_York)")
}

func runPostConfig(cmd *cobra.Command, args []string) error {
	if tzHost == "" {
		return fmt.Errorf("--host flag is required")
	}
	if tzUser == "" {
		return fmt.Errorf("--user flag is required")
	}
	if tzTimezone == "" {
		return fmt.Errorf("--timezone flag is required (e.g., Africa/Algiers, UTC)")
	}

	cfg := pg.TimezoneConfig{
		Host:     tzHost,
		Port:     "5432",
		User:     tzUser,
		Database: "postgres",
		Password: tzPassword,
		Timezone: tzTimezone,
	}

	fmt.Println("")
	fmt.Println(dumpBold.Render(fmt.Sprintf("Setting timezone: %s", cfg.Timezone)))
	fmt.Println("")

	if err := pg.ApplyTimezone(cfg); err != nil {
		return err
	}

	for _, role := range pg.SupabaseRoles {
		fmt.Printf("  %s ALTER ROLE %s SET timezone TO '%s'\n", successStyle.Render("✓"), role, cfg.Timezone)
	}

	fmt.Printf("  %s ALTER DATABASE postgres SET timezone TO '%s'\n", successStyle.Render("✓"), cfg.Timezone)

	currentTime, err := pg.CheckTimezone(cfg)
	if err == nil {
		fmt.Printf("\n  %s Current server time: %s\n", infoStyle.Render("→"), lipgloss.NewStyle().Foreground(lipgloss.Color("14")).Render(currentTime))
	}

	fmt.Println("")

	return nil
}
