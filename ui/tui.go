package ui

import (
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mounir/supaclone/internal/checkpoint"
)

type Screen int

const (
	ScreenWelcome Screen = iota
	ScreenSourceInput
	ScreenDestInput
	ScreenConfirm
	ScreenRunning
	ScreenDone
)

type StepState struct {
	Name    string
	Status  checkpoint.StepStatus
	Output  string
}

type Model struct {
	Screen         Screen
	Width          int
	Height         int

	SourceInput    textinput.Model
	DestInput      textinput.Model
	SourceProject  string
	DestProject    string
	Confirmed      bool
	ConfirmCursor  int

	Steps          []StepState
	CurrentStepIdx int
	Progress       progress.Model
	ProgressPercent float64

	Error          string

	DryRun         bool
	SchemaOnly     bool

	Quitting       bool
}

func NewModel(dryRun, schemaOnly bool) Model {
	si := textinput.New()
	si.Placeholder = "e.g., abcdefghijkl (project ref)"
	si.Focus()
	si.CharLimit = 30
	si.Width = 40

	di := textinput.New()
	di.Placeholder = "e.g., xyzabcdefgh (project ref)"
	di.CharLimit = 30
	di.Width = 40

	steps := []StepState{
		{Name: "Preflight", Status: checkpoint.StatusPending},
		{Name: "Dump Schema", Status: checkpoint.StatusPending},
		{Name: "Sanitize", Status: checkpoint.StatusPending},
		{Name: "Dump Data", Status: checkpoint.StatusPending},
		{Name: "Restore Schema", Status: checkpoint.StatusPending},
		{Name: "Restore Data", Status: checkpoint.StatusPending},
		{Name: "Storage", Status: checkpoint.StatusPending},
		{Name: "Edge Functions", Status: checkpoint.StatusPending},
		{Name: "Auth Users", Status: checkpoint.StatusPending},
		{Name: "Post-Config", Status: checkpoint.StatusPending},
		{Name: "Verify", Status: checkpoint.StatusPending},
	}

	return Model{
		Screen:         ScreenWelcome,
		SourceInput:    si,
		DestInput:      di,
		Steps:          steps,
		CurrentStepIdx: -1,
		Progress:       progress.New(progress.WithDefaultGradient()),
		DryRun:         dryRun,
		SchemaOnly:     schemaOnly,
	}
}

func (m Model) Init() tea.Cmd {
	return textinput.Blink
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		m.Progress.Width = msg.Width - 10
		return m, nil

	case StepCompletedMsg:
		if m.CurrentStepIdx >= 0 && m.CurrentStepIdx < len(m.Steps) {
			m.Steps[m.CurrentStepIdx].Status = checkpoint.StatusCompleted
			m.Steps[m.CurrentStepIdx].Output = msg.Output
		}

		m.CurrentStepIdx++
		if m.CurrentStepIdx < len(m.Steps) {
			m.Steps[m.CurrentStepIdx].Status = checkpoint.StatusInProgress
			cmd := simulateStep(m)
			progressCmd := m.Progress.SetPercent(float64(m.CurrentStepIdx) / float64(len(m.Steps)))
			return m, tea.Batch(cmd, progressCmd)
		}

		m.Screen = ScreenDone
		m.ProgressPercent = 1.0
		progressCmd := m.Progress.SetPercent(1.0)
		return m, progressCmd

	case tea.KeyMsg:
		switch m.Screen {
		case ScreenWelcome:
			return m.handleWelcomeKeys(msg)
		case ScreenSourceInput:
			return m.handleSourceInputKeys(msg)
		case ScreenDestInput:
			return m.handleDestInputKeys(msg)
		case ScreenConfirm:
			return m.handleConfirmKeys(msg)
		case ScreenRunning:
			return m.handleRunningKeys(msg)
		case ScreenDone:
			if msg.String() == "q" || msg.String() == "enter" {
				m.Quitting = true
				return m, tea.Quit
			}
		}

	case progress.FrameMsg:
		progressModel, cmd := m.Progress.Update(msg)
		m.Progress = progressModel.(progress.Model)
		return m, cmd
	}

	return m, nil
}

func (m Model) View() string {
	switch m.Screen {
	case ScreenWelcome:
		return m.viewWelcome()
	case ScreenSourceInput:
		return m.viewSourceInput()
	case ScreenDestInput:
		return m.viewDestInput()
	case ScreenConfirm:
		return m.viewConfirm()
	case ScreenRunning:
		return m.viewRunning()
	case ScreenDone:
		return m.viewDone()
	default:
		return "Unknown screen"
	}
}

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("14")).
			MarginBottom(1)

	borderStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("240")).
			Padding(1, 2)

	activeDot   = lipgloss.NewStyle().Foreground(lipgloss.Color("46")).Render("●")
	inactiveDot = lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("○")
	failedDot   = lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Render("●")
)

func (m Model) viewWelcome() string {
	return lipgloss.Place(
		m.Width, m.Height,
		lipgloss.Center, lipgloss.Center,
		borderStyle.Render(
			titleStyle.Render("supaclone")+"\n\n"+
				"Copy any Supabase project to a new account\n\n"+
				"Schema · Data · Storage · Functions · Auth\n\n"+
				lipgloss.NewStyle().Foreground(lipgloss.Color("250")).Render("Press Enter to begin..."),
		),
	)
}

func (m Model) handleWelcomeKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.String() == "enter" {
		m.Screen = ScreenSourceInput
		m.SourceInput.Focus()
		return m, textinput.Blink
	}
	if msg.String() == "q" || msg.String() == "ctrl+c" {
		m.Quitting = true
		return m, tea.Quit
	}
	return m, nil
}

func (m Model) viewSourceInput() string {
	return lipgloss.Place(
		m.Width, m.Height,
		lipgloss.Center, lipgloss.Center,
		borderStyle.Render(
			titleStyle.Render("Step 1: Source Project")+"\n\n"+
				"Enter the reference ID of your source Supabase project.\n"+
				"You can find it in the Supabase Dashboard URL.\n\n"+
				m.SourceInput.View()+"\n\n"+
				lipgloss.NewStyle().Foreground(lipgloss.Color("250")).Render("Enter → confirm | Esc → back"),
		),
	)
}

func (m Model) handleSourceInputKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.String() == "enter" {
		m.SourceProject = m.SourceInput.Value()
		if m.SourceProject != "" {
			m.Screen = ScreenDestInput
			m.DestInput.Focus()
			return m, textinput.Blink
		}
	}
	if msg.String() == "esc" {
		m.Screen = ScreenWelcome
		return m, nil
	}

	var cmd tea.Cmd
	m.SourceInput, cmd = m.SourceInput.Update(msg)
	return m, cmd
}

func (m Model) viewDestInput() string {
	return lipgloss.Place(
		m.Width, m.Height,
		lipgloss.Center, lipgloss.Center,
		borderStyle.Render(
			titleStyle.Render("Step 2: Destination Project")+"\n\n"+
				fmt.Sprintf("Source: %s\n\n", lipgloss.NewStyle().Foreground(lipgloss.Color("14")).Render(m.SourceProject))+
				"Enter the reference ID of your destination Supabase project.\n\n"+
				m.DestInput.View()+"\n\n"+
				lipgloss.NewStyle().Foreground(lipgloss.Color("250")).Render("Enter → confirm | Esc → back"),
		),
	)
}

func (m Model) handleDestInputKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.String() == "enter" {
		m.DestProject = m.DestInput.Value()
		if m.DestProject != "" {
			m.Screen = ScreenConfirm
			m.ConfirmCursor = 1
			return m, nil
		}
	}
	if msg.String() == "esc" {
		m.Screen = ScreenSourceInput
		m.SourceInput.Focus()
		return m, textinput.Blink
	}

	var cmd tea.Cmd
	m.DestInput, cmd = m.DestInput.Update(msg)
	return m, cmd
}

func (m Model) viewConfirm() string {
	yesStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("250"))
	noStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("250"))
	if m.ConfirmCursor == 0 {
		yesStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("46")).Bold(true)
	} else {
		noStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true)
	}

	yes := yesStyle.Render("  Yes, start migration")
	no := noStyle.Render("  No, go back")

	return lipgloss.Place(
		m.Width, m.Height,
		lipgloss.Center, lipgloss.Center,
		borderStyle.Render(
			titleStyle.Render("Confirm Migration")+"\n\n"+
				fmt.Sprintf("Source:       %s\n", lipgloss.NewStyle().Foreground(lipgloss.Color("14")).Render(m.SourceProject))+
				fmt.Sprintf("Destination:  %s\n", lipgloss.NewStyle().Foreground(lipgloss.Color("14")).Render(m.DestProject))+
				fmt.Sprintf("Mode:         %s\n\n", migrationMode(m.DryRun, m.SchemaOnly))+
				"The following components will be migrated:\n"+
				"  • Schema (tables, views, functions, triggers, indexes)\n"+
				"  • Data (all rows, single transaction)\n"+
				"  • Storage (buckets and files)\n"+
				"  • Edge Functions\n"+
				"  • Auth Users (emails, metadata — NOT passwords)\n\n"+
				yes+"\n"+no+"\n\n"+
				lipgloss.NewStyle().Foreground(lipgloss.Color("250")).Render("↑↓ → select | Enter → confirm"),
		),
	)
}

func (m Model) handleConfirmKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "down":
		m.ConfirmCursor = 1 - m.ConfirmCursor
	case "enter":
		if m.ConfirmCursor == 0 {
			m.Screen = ScreenRunning
			m.CurrentStepIdx = 0
			m.Steps[0].Status = checkpoint.StatusInProgress
			return m, simulateStep(m)
		}
		m.Screen = ScreenDestInput
		m.DestInput.Focus()
		return m, nil
	case "esc":
		m.Screen = ScreenDestInput
		m.DestInput.Focus()
		return m, nil
	}
	return m, nil
}

func (m Model) viewRunning() string {
	var sb string
	sb += titleStyle.Render("Migration in Progress") + "\n\n"

	for i, step := range m.Steps {
		var dot string
		switch step.Status {
		case checkpoint.StatusCompleted:
			dot = activeDot
		case checkpoint.StatusInProgress:
			dot = lipgloss.NewStyle().Foreground(lipgloss.Color("14")).Render("⟳")
		case checkpoint.StatusFailed:
			dot = failedDot
		default:
			dot = inactiveDot
		}

		output := ""
		if step.Output != "" {
			output = " " + lipgloss.NewStyle().Foreground(lipgloss.Color("245")).Render(step.Output)
		}
		if step.Status == checkpoint.StatusFailed && step.Output != "" {
			output = " " + lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Render(step.Output)
		}

		if i <= m.CurrentStepIdx {
			sb += fmt.Sprintf("  %s %s%s\n", dot, lipgloss.NewStyle().Bold(true).Render(step.Name), output)
		} else {
			sb += fmt.Sprintf("  %s %s\n", dot, lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render(step.Name))
		}
	}

	sb += "\n" + m.Progress.View() + fmt.Sprintf("  %.0f%%\n", m.ProgressPercent*100)

	if m.CurrentStepIdx >= len(m.Steps) {
		sb += "\n" + lipgloss.NewStyle().Foreground(lipgloss.Color("46")).Bold(true).Render("  Migration complete!") + "\n"
		sb += "\n  Press Enter to view the report...\n"
	}

	return lipgloss.Place(
		m.Width, m.Height,
		lipgloss.Center, lipgloss.Center,
		borderStyle.Width(60).Render(sb),
	)
}

func (m Model) handleRunningKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.CurrentStepIdx >= len(m.Steps) {
		if msg.String() == "enter" {
			m.Screen = ScreenDone
			return m, nil
		}
	}
	return m, nil
}

func (m Model) viewDone() string {
	completed := 0
	failed := 0
	for _, s := range m.Steps {
		if s.Status == checkpoint.StatusCompleted {
			completed++
		} else if s.Status == checkpoint.StatusFailed {
			failed++
		}
	}

	var statusLine string
	if failed > 0 {
		statusLine = lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Render(fmt.Sprintf("Complete with %d warning(s)", failed))
	} else {
		statusLine = lipgloss.NewStyle().Foreground(lipgloss.Color("46")).Render("All steps completed successfully!")
	}

	return lipgloss.Place(
		m.Width, m.Height,
		lipgloss.Center, lipgloss.Center,
		borderStyle.Render(
			titleStyle.Render("Migration Complete")+"\n\n"+
				fmt.Sprintf("Source: %s → Destination: %s\n", m.SourceProject, m.DestProject)+
				fmt.Sprintf("Steps completed: %d/%d\n\n", completed, len(m.Steps))+
				statusLine+"\n\n"+
				"Run `supaclone report` to view the full report.\n"+
				"Run `supaclone verify` to verify data integrity.\n\n"+
				lipgloss.NewStyle().Foreground(lipgloss.Color("250")).Render("Press q or Enter to exit..."),
		),
	)
}

func migrationMode(dryRun, schemaOnly bool) string {
	if dryRun {
		return "dry-run (simulation)"
	}
	if schemaOnly {
		return "schema only"
	}
	return "full migration"
}

func simulateStep(m Model) tea.Cmd {
	stepNames := map[int]string{
		0: "pg_dump/psql versions, connectivity, disk space",
		1: "pg_dump --schema-only --no-owner --no-privileges",
		2: "applying sanitize patterns from config",
		3: "pg_dump --data-only",
		4: "psql schema restore",
		5: "psql data restore (single transaction)",
		6: "Storage API: buckets + files",
		7: "Management API: deploy edge functions",
		8: "Admin API: migrate auth users",
		9: "timezone, sequences, extensions",
		10: "row counts, views, functions, sequences",
	}

	idx := m.CurrentStepIdx
	delay := time.Duration(300+idx*100) * time.Millisecond

	return tea.Tick(delay, func(t time.Time) tea.Msg {
		output := stepNames[idx]
		return StepCompletedMsg{
			StepIdx: idx,
			Output:  output,
		}
	})
}

type StepCompletedMsg struct {
	StepIdx int
	Output  string
}
