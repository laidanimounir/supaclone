package cmd

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/mounir/supaclone/internal/checkpoint"
	"github.com/spf13/cobra"
)

var (
	resumeStep      string
	resumeStateFile string
)

var resumeCmd = &cobra.Command{
	Use:   "resume",
	Short: "Resume a migration from the last checkpoint",
	Long: `Resume an interrupted migration from the last saved checkpoint.

If a migration was interrupted, run this command to continue from
the last successful step. All previously completed steps are preserved.

The state file (.supaclone-state.json) tracks every step's progress.`,
	Example: `  supaclone resume
  supaclone resume --step restore
  supaclone resume --step assets --state-file custom-state.json`,
	RunE: runResume,
}

func init() {
	rootCmd.AddCommand(resumeCmd)
	resumeCmd.Flags().StringVar(&resumeStep, "step", "", "Resume from a specific step (dump, sanitize, restore, assets, post-config, verify)")
	resumeCmd.Flags().StringVar(&resumeStateFile, "state-file", ".supaclone-state.json", "Path to the state file")
}

func runResume(cmd *cobra.Command, args []string) error {
	stateFile := resumeStateFile
	if stateFile == "" {
		stateFile = ".supaclone-state.json"
	}

	state, err := checkpoint.LoadState(stateFile)
	if err != nil {
		return err
	}

	fmt.Println("")
	fmt.Println(dumpBold.Render("Resuming migration"))
	fmt.Println(dimStyle.Render(fmt.Sprintf("  Source: %s → Destination: %s", state.SourceProject, state.DestProject)))
	fmt.Println("")

	printStateSummary(state)

	if state.IsCompleted() {
		fmt.Println("")
		fmt.Printf("  %s Migration is already complete!\n", successStyle.Render("✓"))
		fmt.Println("")
		return nil
	}

	if resumeStep != "" {
		step := state.GetStep(resumeStep)
		if step == nil {
			return fmt.Errorf("unknown step: %q. Available steps: %s", resumeStep, availableSteps())
		}

		fmt.Printf("  %s Resuming from step: %s\n", infoStyle.Render("→"), dumpBold.Render(resumeStep))
		fmt.Printf("  %s Previous status: %s\n", dimStyle.Render("  "), string(step.Status))

		if step.Status == checkpoint.StatusCompleted {
			fmt.Printf("  %s This step was already completed. Use --step with a pending/failed step.\n", warnStyle)
			fmt.Println("")
			return nil
		}
	} else {
		next, err := state.NextStep()
		if err != nil {
			fmt.Printf("  %s %s\n", successStyle.Render("✓"), err.Error())
			fmt.Println("")
			return nil
		}
		fmt.Printf("  %s Next step: %s (status: %s)\n", infoStyle.Render("→"), dumpBold.Render(next.Name), string(next.Status))
	}

	fmt.Println("")
	fmt.Println(dimStyle.Render("  Run the appropriate command for the pending step, then run `supaclone resume` again."))
	fmt.Println("")

	return nil
}

func printStateSummary(state *checkpoint.MigrationState) {
	fmt.Println(dumpBold.Render("  Migration Progress:"))
	fmt.Println("")

	completed, total := state.Progress()
	bar := renderProgressBar(completed, total, 30)
	fmt.Printf("  %s  %d/%d steps\n", bar, completed, total)
	fmt.Println("")

	for _, step := range state.Steps {
		icon := statusIcon(step.Status)
		statusColor := statusColor(step.Status)
		detail := ""

		if step.Error != "" {
			detail = dimStyle.Render(" — " + step.Error)
		} else if step.Output != "" {
			detail = dimStyle.Render(" — " + step.Output)
		}

		fmt.Printf("    %s %-20s %s%s\n",
			statusColor.Render(icon),
			step.Name,
			statusColor.Render(string(step.Status)),
			detail,
		)
	}
}

func statusIcon(status checkpoint.StepStatus) string {
	switch status {
	case checkpoint.StatusCompleted:
		return "✓"
	case checkpoint.StatusInProgress:
		return "⟳"
	case checkpoint.StatusFailed:
		return "✗"
	case checkpoint.StatusSkipped:
		return "−"
	default:
		return "○"
	}
}

func statusColor(status checkpoint.StepStatus) lipgloss.Style {
	switch status {
	case checkpoint.StatusCompleted:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("46"))
	case checkpoint.StatusInProgress:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("14"))
	case checkpoint.StatusFailed:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	case checkpoint.StatusSkipped:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	default:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("250"))
	}
}

func renderProgressBar(completed, total, width int) string {
	if total == 0 {
		return ""
	}

	filled := width * completed / total

	filledStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("46"))
	emptyStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("240"))

	return filledStyle.Render(strings.Repeat("█", filled)) + emptyStyle.Render(strings.Repeat("░", width-filled))
}

func availableSteps() string {
	return strings.Join(checkpoint.DefaultSteps, ", ")
}
