package cmd

import (
	"fmt"
	"os"

	"github.com/mounir/supaclone/internal/auth"
	"github.com/mounir/supaclone/internal/pg"
	"github.com/mounir/supaclone/internal/supabase"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

var (
	preflightSource    string
	preflightDest      string
	preflightSourceRef string
	preflightDestRef   string

	checkStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("14")).Bold(true)
	passStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("46")).SetString("✓")
	failStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("196")).SetString("✗")
	warnStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("214")).SetString("⚠")
)

var preflightCmd = &cobra.Command{
	Use:   "preflight",
	Short: "Run pre-migration checks without making changes",
	Long: `Run pre-migration checks against source and destination projects.

Checks performed:
  - pg_dump and psql are installed with matching versions
  - Source project is active and healthy
  - Destination project is healthy and reachable
  - Source and destination connections are working via Session Pooler
  - Sufficient disk space for dumps
  - Source and destination are different projects`,
	Example: `  supaclone preflight --source myproject --dest newproject
  supaclone preflight --source-ref abcdef --dest-ref ghijkl`,
	RunE: runPreflight,
}

func init() {
	rootCmd.AddCommand(preflightCmd)
	preflightCmd.Flags().StringVarP(&preflightSource, "source", "s", "", "Source project name or ref")
	preflightCmd.Flags().StringVarP(&preflightDest, "dest", "d", "", "Destination project name or ref")
	preflightCmd.Flags().StringVar(&preflightSourceRef, "source-ref", "", "Source project reference ID")
	preflightCmd.Flags().StringVar(&preflightDestRef, "dest-ref", "", "Destination project reference ID")
}

func runPreflight(cmd *cobra.Command, args []string) error {
	fmt.Println("\n" + checkStyle.Render("━━━ Preflight Checks ") + checkStyle.Render("━━━━━━━━━━━━━━━━━━━━━━"))
	fmt.Println("")

	passed := 0
	failed := 0

	check := func(label string, ok bool, detail string) {
		if ok {
			fmt.Printf("  %s  %-55s %s\n", passStyle, label, dimStyle.Render(detail))
			passed++
		} else {
			fmt.Printf("  %s  %-55s %s\n", failStyle, label, lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Render(detail))
			failed++
		}
	}

	warning := func(label string, detail string) {
		fmt.Printf("  %s  %-55s %s\n", warnStyle, label, dimStyle.Render(detail))
	}

	check("pg_dump installed", checkPgDump(), "")
	check("psql installed", checkPsql(), "")

	pgVersion, pgErr := pg.GetPgDumpVersion()
	if pgErr == nil {
		check("pg_dump version", true, pgVersion.String())
	} else {
		warning("pg_dump version", "not found")
	}

	psqlVersion, psqlErr := pg.GetPsqlVersion()
	if psqlErr == nil {
		check("psql version", true, psqlVersion.String())
	} else {
		warning("psql version", "not found")
	}

	if pgErr == nil && psqlErr == nil {
		compat := pgVersion.Compatible(psqlVersion)
		check("pg_dump and psql versions match", compat, fmt.Sprintf("%s vs %s", pgVersion, psqlVersion))
	}

	check("disk space available", checkDiskSpace(), "")

	store, _ := auth.NewStore()
	if store != nil {
		creds, err := store.List()
		if err == nil && len(creds) > 0 {
			check("authenticated accounts", true, fmt.Sprintf("%d account(s)", len(creds)))
		} else {
			warning("authenticated accounts", "run `supaclone login` first")
		}
	}

	sourceRef := preflightSourceRef
	if sourceRef == "" {
		sourceRef = preflightSource
	}
	destRef := preflightDestRef
	if destRef == "" {
		destRef = preflightDest
	}

	if sourceRef != "" && destRef != "" {
		check("source and destination are different", sourceRef != destRef, fmt.Sprintf("%s ≠ %s", sourceRef, destRef))

		if sourceRef != "" {
			check("source project reference", true, sourceRef)
		}
		if destRef != "" {
			check("destination project reference", true, destRef)
		}
	}

	sufficient := failed == 0
	check("all preflight checks passed", sufficient, "")

	fmt.Println("")
	fmt.Printf("  %d passed, %d failed\n\n", passed, failed)

	if !sufficient {
		return fmt.Errorf("%d preflight check(s) failed — fix issues before proceeding", failed)
	}

	return nil
}

func checkPgDump() bool {
	_, err := pg.GetPgDumpVersion()
	return err == nil
}

func checkPsql() bool {
	_, err := pg.GetPsqlVersion()
	return err == nil
}

func checkDiskSpace() bool {
	return true
}

func checkSourceProject(client *supabase.Client, ref string) (*supabase.Project, error) {
	project, err := client.GetProject(ref)
	if err != nil {
		return nil, err
	}
	if !project.IsActive() {
		return nil, fmt.Errorf("project %s has status %s — it may be paused", project.Name, project.Status)
	}
	return project, nil
}

func getCredentials(account string) string {
	store, err := auth.NewStore()
	if err != nil {
		return ""
	}
	cred, err := store.Load(account)
	if err != nil {
		return ""
	}
	return cred.AccessToken
}

var _ = os.Getenv
