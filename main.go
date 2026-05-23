package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/mounir/supaclone/cmd"
)

var version = "0.1.0-alpha"

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--version" {
		verStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("14"))
		dimStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
		fmt.Printf("%s %s\n", verStyle.Render("supaclone"), dimStyle.Render("v"+version))
		os.Exit(0)
	}

	err := cmd.Execute()
	if err != nil {
		errStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true)
		dimStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
		msg := err.Error()

		fmt.Fprintf(os.Stderr, "\n  %s %s\n", errStyle.Render("✗"), errStyle.Render(userFriendlyMessage(msg)))

		if strings.Contains(strings.ToLower(msg), "connection") ||
			strings.Contains(strings.ToLower(msg), "password") ||
			strings.Contains(strings.ToLower(msg), "version") {
			fmt.Fprintf(os.Stderr, "  %s\n", dimStyle.Render("Run `supaclone preflight` to diagnose issues."))
		}

		os.Exit(1)
	}
}

func userFriendlyMessage(msg string) string {
	lower := strings.ToLower(msg)

	switch {
	case strings.Contains(lower, "pg_dump"):
		return "PostgreSQL dump tool failed. Check that pg_dump 17 is installed and in PATH."
	case strings.Contains(lower, "psql"):
		return "PostgreSQL client failed. Check that psql 17 is installed and in PATH."
	case strings.Contains(lower, "connection refused"):
		return "Could not reach the database. Check the host and port, or verify the project is active."
	case strings.Contains(lower, "password"):
		return "Authentication failed. Run `supaclone login` to re-authenticate."
	case strings.Contains(lower, "version"):
		return "Version mismatch detected. Run `supaclone preflight` for details."
	default:
		return msg
	}
}
