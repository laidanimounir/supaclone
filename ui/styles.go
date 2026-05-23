package ui

import "github.com/charmbracelet/lipgloss"

var (
	SuccessStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("46")).Bold(true)
	ErrorStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true)
	WarningStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Bold(true)
	InfoStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("14")).Bold(true)
	DimStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	BoldStyle    = lipgloss.NewStyle().Bold(true)
	HeadingStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("14")).Bold(true)

	SuccessIcon = SuccessStyle.Render("✓")
	ErrorIcon   = ErrorStyle.Render("✗")
	WarningIcon = WarningStyle.Render("⚠")
	InfoIcon     = InfoStyle.Render("→")
	DotIcon     = SuccessStyle.Render("◆")

	BorderStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("240")).
			Padding(0, 1)

	DividerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("240"))

	StepStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("14")).
			PaddingTop(1)

	GradientColors = []lipgloss.Color{
		"39",
		"45",
		"51",
		"87",
		"123",
		"159",
		"195",
	}

	TableHeaderStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("14")).
			Background(lipgloss.Color("236")).
			Padding(0, 1)

	TableRowStyle = lipgloss.NewStyle().
			Padding(0, 1)
)

func Divider(width int) string {
	if width <= 0 {
		width = 60
	}
	return DividerStyle.Render(repeatChar("━", width))
}

func repeatChar(ch string, n int) string {
	result := ""
	for i := 0; i < n; i++ {
		result += ch
	}
	return result
}

func PadRight(s string, width int) string {
	if len(s) >= width {
		return s
	}
	return s + repeatChar(" ", width-len(s))
}
