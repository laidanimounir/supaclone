package checkpoint

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

type StepStatus string

const (
	StatusPending    StepStatus = "pending"
	StatusInProgress StepStatus = "in_progress"
	StatusCompleted  StepStatus = "completed"
	StatusFailed     StepStatus = "failed"
	StatusSkipped    StepStatus = "skipped"
)

type MigrationStep struct {
	Name      string     `json:"name"`
	Status    StepStatus `json:"status"`
	StartedAt *time.Time `json:"started_at,omitempty"`
	EndedAt   *time.Time `json:"ended_at,omitempty"`
	Error     string     `json:"error,omitempty"`
	Output    string     `json:"output,omitempty"`
}

type MigrationState struct {
	Version         string          `json:"version"`
	SourceProject   string          `json:"source_project"`
	DestProject     string          `json:"dest_project"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
	Steps           []MigrationStep `json:"steps"`
	StateFile       string          `json:"-"`
}

var DefaultSteps = []string{
	"preflight",
	"dump_schema",
	"sanitize",
	"dump_data",
	"restore_schema",
	"restore_data",
	"storage",
	"edge_functions",
	"auth_users",
	"post_config",
	"verify",
}

func NewMigrationState(sourceProject, destProject string) *MigrationState {
	now := time.Now()
	state := &MigrationState{
		Version:       "0.1.0",
		SourceProject: sourceProject,
		DestProject:   destProject,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	for _, stepName := range DefaultSteps {
		state.Steps = append(state.Steps, MigrationStep{
			Name:   stepName,
			Status: StatusPending,
		})
	}

	return state
}

func LoadState(path string) (*MigrationState, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("no checkpoint file found at %s", path)
		}
		return nil, fmt.Errorf("cannot read state file: %w", err)
	}

	var state MigrationState
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, fmt.Errorf("cannot parse state file: %w", err)
	}

	state.StateFile = path
	return &state, nil
}

func (s *MigrationState) Save() error {
	if s.StateFile == "" {
		s.StateFile = ".supaclone-state.json"
	}

	s.UpdatedAt = time.Now()

	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("cannot marshal state: %w", err)
	}

	if err := os.WriteFile(s.StateFile, data, 0644); err != nil {
		return fmt.Errorf("cannot write state file: %w", err)
	}

	return nil
}

func (s *MigrationState) StartStep(name string) error {
	now := time.Now()
	for i := range s.Steps {
		if s.Steps[i].Name == name {
			if s.Steps[i].Status == StatusCompleted {
				return fmt.Errorf("step %q already completed", name)
			}
			s.Steps[i].Status = StatusInProgress
			s.Steps[i].StartedAt = &now
			s.Steps[i].Error = ""
			s.Steps[i].Output = ""
			return s.Save()
		}
	}
	return fmt.Errorf("unknown step: %q", name)
}

func (s *MigrationState) CompleteStep(name, output string) error {
	now := time.Now()
	for i := range s.Steps {
		if s.Steps[i].Name == name {
			s.Steps[i].Status = StatusCompleted
			s.Steps[i].EndedAt = &now
			s.Steps[i].Output = output
			return s.Save()
		}
	}
	return fmt.Errorf("unknown step: %q", name)
}

func (s *MigrationState) FailStep(name string, err error) error {
	now := time.Now()
	for i := range s.Steps {
		if s.Steps[i].Name == name {
			s.Steps[i].Status = StatusFailed
			s.Steps[i].EndedAt = &now
			s.Steps[i].Error = err.Error()
			return s.Save()
		}
	}
	return fmt.Errorf("unknown step: %q", name)
}

func (s *MigrationState) NextStep() (*MigrationStep, error) {
	for i := range s.Steps {
		if s.Steps[i].Status == StatusPending {
			return &s.Steps[i], nil
		}
		if s.Steps[i].Status == StatusFailed {
			return &s.Steps[i], nil
		}
	}
	return nil, fmt.Errorf("all steps completed")
}

func (s *MigrationState) GetStep(name string) *MigrationStep {
	for i := range s.Steps {
		if s.Steps[i].Name == name {
			return &s.Steps[i]
		}
	}
	return nil
}

func (s *MigrationState) IsCompleted() bool {
	for _, step := range s.Steps {
		if step.Status != StatusCompleted && step.Status != StatusSkipped {
			return false
		}
	}
	return true
}

func (s *MigrationState) Progress() (completed, total int) {
	total = len(s.Steps)
	for _, step := range s.Steps {
		if step.Status == StatusCompleted || step.Status == StatusSkipped {
			completed++
		}
	}
	return
}
