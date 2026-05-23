package pg

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type RestoreOptions struct {
	Host     string
	Port     string
	User     string
	Database string
	Password string

	InputFile              string
	SingleTransaction      bool
	OnErrorStop            bool
	UseReplicationRole     bool
}

func (o RestoreOptions) Validate() error {
	if o.Host == "" {
		return fmt.Errorf("host is required")
	}
	if o.User == "" {
		return fmt.Errorf("user is required")
	}
	if o.Database == "" {
		return fmt.Errorf("database is required")
	}
	if o.InputFile == "" {
		return fmt.Errorf("input file is required")
	}
	return nil
}

func (o RestoreOptions) BuildArgs() []string {
	args := []string{
		"-h", o.Host,
		"-p", defaultRestorePort(o.Port),
		"-U", o.User,
		"-d", o.Database,
	}

	if o.OnErrorStop {
		args = append(args, "-v", "ON_ERROR_STOP=1")
	}

	if o.SingleTransaction {
		args = append(args, "--single-transaction")
	}

	args = append(args, "-f", o.InputFile)

	return args
}

func RunRestore(opts RestoreOptions) (*RestoreResult, error) {
	if err := opts.Validate(); err != nil {
		return nil, err
	}

	if opts.UseReplicationRole {
		err := wrapWithReplicationRole(opts.InputFile)
		if err != nil {
			return nil, fmt.Errorf("cannot wrap with replication role: %w", err)
		}
	}

	args := opts.BuildArgs()
	cmd := exec.Command("psql", args...)
	cmd.Env = append(os.Environ(), fmt.Sprintf("PGPASSWORD=%s", opts.Password))

	out, err := cmd.CombinedOutput()
	output := strings.TrimSpace(string(out))

	result := &RestoreResult{
		InputFile: opts.InputFile,
		Output:    output,
	}

	if err != nil {
		return result, fmt.Errorf("psql restore failed: %w\nOutput: %s", err, output)
	}

	result.Success = true
	result.TablesCreated = countOccurrences(output, "CREATE TABLE")
	result.ViewsCreated = countOccurrences(output, "CREATE VIEW")
	result.FunctionsCreated = countOccurrences(output, "CREATE FUNCTION")
	result.TriggersCreated = countOccurrences(output, "CREATE TRIGGER")
	result.IndexesCreated = countOccurrences(output, "CREATE INDEX")
	result.ForeignKeysCreated = countOccurrences(output, "FOREIGN KEY")
	result.RowsInserted = parseCopyCount(output)

	return result, nil
}

type RestoreResult struct {
	InputFile         string
	Output            string
	Success           bool
	TablesCreated     int
	ViewsCreated      int
	FunctionsCreated  int
	TriggersCreated   int
	IndexesCreated    int
	ForeignKeysCreated int
	RowsInserted      int
}

func (r RestoreResult) Summary() string {
	parts := []string{}
	if r.TablesCreated > 0 {
		parts = append(parts, fmt.Sprintf("%d tables", r.TablesCreated))
	}
	if r.ViewsCreated > 0 {
		parts = append(parts, fmt.Sprintf("%d views", r.ViewsCreated))
	}
	if r.FunctionsCreated > 0 {
		parts = append(parts, fmt.Sprintf("%d functions", r.FunctionsCreated))
	}
	if r.TriggersCreated > 0 {
		parts = append(parts, fmt.Sprintf("%d triggers", r.TriggersCreated))
	}
	if r.IndexesCreated > 0 {
		parts = append(parts, fmt.Sprintf("%d indexes", r.IndexesCreated))
	}
	if r.ForeignKeysCreated > 0 {
		parts = append(parts, fmt.Sprintf("%d foreign keys", r.ForeignKeysCreated))
	}
	if r.RowsInserted > 0 {
		parts = append(parts, fmt.Sprintf("%d rows", r.RowsInserted))
	}
	return strings.Join(parts, ", ")
}

func defaultRestorePort(port string) string {
	if port == "" {
		return "5432"
	}
	return port
}

func parseCopyCount(output string) int {
	total := 0
	for _, line := range strings.Split(output, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "COPY") {
			total++
		}
	}
	return total
}

func wrapWithReplicationRole(inputFile string) error {
	data, err := os.ReadFile(inputFile)
	if err != nil {
		return fmt.Errorf("cannot read %s: %w", inputFile, err)
	}

	wrapped := "SET session_replication_role = replica;\n" +
		string(data) +
		"\nSET session_replication_role = DEFAULT;\n"

	if err := os.WriteFile(inputFile, []byte(wrapped), 0644); err != nil {
		return fmt.Errorf("cannot write %s: %w", inputFile, err)
	}

	return nil
}
