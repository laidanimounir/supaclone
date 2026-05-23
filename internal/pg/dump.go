package pg

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type DumpOptions struct {
	Host     string
	Port     string
	User     string
	Database string
	Password string
	Schema   string

	SchemaOnly bool
	DataOnly   bool
	NoOwner    bool
	NoPrivileges bool

	OutputFile string
}

func (o DumpOptions) Validate() error {
	if o.Host == "" {
		return fmt.Errorf("host is required")
	}
	if o.User == "" {
		return fmt.Errorf("user is required")
	}
	if o.Database == "" {
		return fmt.Errorf("database is required")
	}
	if o.OutputFile == "" {
		return fmt.Errorf("output file is required")
	}
	if o.SchemaOnly && o.DataOnly {
		return fmt.Errorf("cannot use both --schema-only and --data-only")
	}
	return nil
}

func (o DumpOptions) BuildArgs() []string {
	args := []string{
		"-h", o.Host,
		"-p", defaultPort(o.Port),
		"-U", o.User,
		"-d", o.Database,
	}

	if o.SchemaOnly {
		args = append(args, "--schema-only")
	}

	if o.DataOnly {
		args = append(args, "--data-only")
	}

	if o.NoOwner {
		args = append(args, "--no-owner")
	}

	if o.NoPrivileges {
		args = append(args, "--no-privileges")
	}

	if o.Schema != "" {
		args = append(args, "--schema="+o.Schema)
	}

	args = append(args, "-f", o.OutputFile)

	return args
}

func RunDump(opts DumpOptions) (*DumpResult, error) {
	if err := opts.Validate(); err != nil {
		return nil, err
	}

	args := opts.BuildArgs()
	cmd := exec.Command("pg_dump", args...)
	cmd.Env = append(os.Environ(), fmt.Sprintf("PGPASSWORD=%s", opts.Password))

	out, err := cmd.CombinedOutput()
	output := strings.TrimSpace(string(out))

	if err != nil {
		return nil, fmt.Errorf("pg_dump failed: %w\nOutput: %s", err, output)
	}

	result := &DumpResult{File: opts.OutputFile}

	info, err := os.Stat(opts.OutputFile)
	if err != nil {
		return nil, fmt.Errorf("dump file created but cannot stat: %w", err)
	}

	result.SizeBytes = info.Size()
	result.LineCount, result.TableCount, result.ViewCount, result.FunctionCount, result.TriggerCount = analyzeDump(opts.OutputFile)

	return result, nil
}

type DumpResult struct {
	File          string
	SizeBytes     int64
	LineCount     int
	TableCount    int
	ViewCount     int
	FunctionCount int
	TriggerCount  int
}

func (r DumpResult) Summary() string {
	return fmt.Sprintf("%d lines (%d tables, %d views, %d functions, %d triggers)",
		r.LineCount, r.TableCount, r.ViewCount, r.FunctionCount, r.TriggerCount)
}

func analyzeDump(file string) (lines, tables, views, functions, triggers int) {
	data, err := os.ReadFile(file)
	if err != nil {
		return 0, 0, 0, 0, 0
	}

	content := string(data)
	lines = countLines(content)
	tables = countOccurrences(content, "CREATE TABLE ")
	views = countOccurrences(content, "CREATE VIEW ") + countOccurrences(content, "CREATE MATERIALIZED VIEW ")
	functions = countOccurrences(content, "CREATE FUNCTION ")
	triggers = countOccurrences(content, "CREATE TRIGGER ")

	return
}

func countLines(s string) int {
	if s == "" {
		return 0
	}
	return strings.Count(s, "\n") + 1
}

func countOccurrences(s, substr string) int {
	return strings.Count(s, substr)
}

func defaultPort(port string) string {
	if port == "" {
		return "5432"
	}
	return port
}
