package report

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/mounir/supaclone/internal/checkpoint"
)

type MigrationReport struct {
	SourceProject string
	DestProject   string
	StartedAt     time.Time
	CompletedAt   time.Time
	Duration      time.Duration
	Status        string
	Components    []ComponentResult
	RowCounts     []RowCountComparison
	ManualActions []string
}

type ComponentResult struct {
	Name    string
	Status  string
	Details string
}

type RowCountComparison struct {
	Table  string
	Source int
	Dest   int
	Match  bool
}

func GenerateFromState(state *checkpoint.MigrationState, destURL string) *MigrationReport {
	report := &MigrationReport{
		SourceProject: state.SourceProject,
		DestProject:   state.DestProject,
		StartedAt:     state.CreatedAt,
		CompletedAt:   state.UpdatedAt,
		Duration:      state.UpdatedAt.Sub(state.CreatedAt),
	}

	if state.IsCompleted() {
		report.Status = "Complete"
	} else {
		report.Status = "Partial — some steps failed or were skipped"
	}

	for _, step := range state.Steps {
		comp := ComponentResult{Name: humanizeStepName(step.Name)}

		switch step.Status {
		case checkpoint.StatusCompleted:
			comp.Status = "✅"
			comp.Details = step.Output
		case checkpoint.StatusFailed:
			comp.Status = "❌"
			comp.Details = step.Error
		case checkpoint.StatusSkipped:
			comp.Status = "⏭️"
			comp.Details = "Skipped"
		default:
			comp.Status = "⏳"
			comp.Details = "Not run"
		}

		report.Components = append(report.Components, comp)
	}

	authCount := getAuthCount()
	if authCount > 0 {
		report.ManualActions = append(report.ManualActions,
			fmt.Sprintf("**Auth passwords** — %d users must use \"Forgot Password\" to set a new password.\n  → Send them to: %s/auth/v1/recover", authCount, destURL))
	}

	report.ManualActions = append(report.ManualActions,
		"**API keys** — Update these in your client apps",
		"**Vault secrets** — Recreate them at Dashboard → Vault")

	return report
}

func (r *MigrationReport) WriteMarkdown(outputPath string) error {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("# Migration Report — %s\n\n", r.CompletedAt.Format("2006-01-02 15:04 UTC")))
	sb.WriteString("## Summary\n\n")
	sb.WriteString(fmt.Sprintf("- **Source:** %s → **Destination:** %s\n", r.SourceProject, r.DestProject))
	sb.WriteString(fmt.Sprintf("- **Duration:** %s\n", r.Duration.Round(time.Second)))
	sb.WriteString(fmt.Sprintf("- **Status:** %s\n\n", r.Status))

	sb.WriteString("## Migration Steps\n\n")
	sb.WriteString("| Step | Status | Details |\n")
	sb.WriteString("|------|--------|---------|\n")
	for _, c := range r.Components {
		sb.WriteString(fmt.Sprintf("| %s | %s | %s |\n", c.Name, c.Status, c.Details))
	}
	sb.WriteString("\n")

	if len(r.RowCounts) > 0 {
		sb.WriteString("## Row Count Verification\n\n")
		sb.WriteString("| Table | Source | Destination | Match |\n")
		sb.WriteString("|-------|--------|-------------|-------|\n")
		for _, rc := range r.RowCounts {
			matchIcon := "❌"
			if rc.Match {
				matchIcon = "✅"
			}
			sb.WriteString(fmt.Sprintf("| %s | %d | %d | %s |\n", rc.Table, rc.Source, rc.Dest, matchIcon))
		}
		sb.WriteString("\n")
	}

	if len(r.ManualActions) > 0 {
		sb.WriteString("## Manual Actions Required\n\n")
		for i, action := range r.ManualActions {
			sb.WriteString(fmt.Sprintf("%d. %s\n\n", i+1, action))
		}
	}

	if err := os.WriteFile(outputPath, []byte(sb.String()), 0644); err != nil {
		return fmt.Errorf("cannot write report: %w", err)
	}

	return nil
}

func humanizeStepName(name string) string {
	switch name {
	case "dump_schema":
		return "Schema Dump"
	case "dump_data":
		return "Data Dump"
	case "restore_schema":
		return "Schema Restore"
	case "restore_data":
		return "Data Restore"
	case "edge_functions":
		return "Edge Functions"
	case "auth_users":
		return "Auth Users"
	case "post_config":
		return "Post-Config"
	default:
		return strings.ReplaceAll(strings.Title(strings.ReplaceAll(name, "_", " ")), " ", " ")
	}
}

func getAuthCount() int {
	return 0
}
