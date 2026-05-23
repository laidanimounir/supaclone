package console

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	SuccessIcon = lipgloss.NewStyle().Foreground(lipgloss.Color("46")).Bold(true).Render("✓")
	ErrorIcon   = lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true).Render("✗")
	WarnIcon    = lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Bold(true).Render("⚠")
	InfoIcon    = lipgloss.NewStyle().Foreground(lipgloss.Color("14")).Bold(true).Render("→")

	Success = lipgloss.NewStyle().Foreground(lipgloss.Color("46")).Bold(true)
	Error   = lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true)
	Warning = lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Bold(true)
	Info    = lipgloss.NewStyle().Foreground(lipgloss.Color("14")).Bold(true)
	Dim     = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	Bold    = lipgloss.NewStyle().Bold(true)

	Title = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("14")).
		Border(lipgloss.NormalBorder(), false, false, true, false).
		BorderForeground(lipgloss.Color("240"))

	Section = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("14")).
		PaddingTop(1)
)

func PrintSuccess(msg string) {
	fmt.Printf("  %s %s\n", SuccessIcon, Success.Render(msg))
}

func PrintError(msg string) {
	fmt.Printf("  %s %s\n", ErrorIcon, Error.Render(msg))
}

func PrintWarning(msg string) {
	fmt.Printf("  %s %s\n", WarnIcon, Warning.Render(msg))
}

func PrintInfo(msg string) {
	fmt.Printf("  %s %s\n", InfoIcon, Dim.Render(msg))
}

func PrintStep(step int, total int, name string) {
	fmt.Printf("\n%s\n", Section.Render(fmt.Sprintf("[%d/%d] %s", step, total, name)))
}

func PrintSummary(entries map[string]string) {
	maxKeyLen := 0
	for k := range entries {
		if len(k) > maxKeyLen {
			maxKeyLen = len(k)
		}
	}

	for k, v := range entries {
		padding := strings.Repeat(" ", maxKeyLen-len(k)+2)
		fmt.Printf("  %s%s%s\n", Bold.Render(k+":"), padding, Dim.Render(v))
	}
}

func PrintSeparator() {
	fmt.Println(Dim.Render(strings.Repeat("━", 60)))
}

func WrapError(context string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", Error.Render(context), err)
}

func UserFriendlyError(err error) string {
	msg := err.Error()

	replacements := map[string]string{
		"pg_dump: error":          "PostgreSQL dump tool error",
		"psql: error":             "PostgreSQL client error",
		"connection refused":      "Could not reach the database — check the host and port, or if the project is paused",
		"password authentication": "Wrong database password — reset it from Supabase Dashboard → Project Settings → Database",
		"tenant/user not found":   "Database user not found — the project may still be initializing (wait 2-3 minutes)",
		"server version mismatch": "pg_dump/psql version doesn't match the server — install PostgreSQL 17 client tools",
	}

	for pattern, friendly := range replacements {
		if strings.Contains(strings.ToLower(msg), strings.ToLower(pattern)) {
			return Error.Render(friendly) + "\n\n" + Dim.Render(msg)
		}
	}

	return Error.Render(msg)
}
