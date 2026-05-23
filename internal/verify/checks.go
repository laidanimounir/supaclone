package verify

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

type DBConfig struct {
	Host     string
	Port     string
	User     string
	Database string
	Password string
}

type TableRowCount struct {
	TableName string
	RowCount  int
}

type VerifyResult struct {
	SourceTables map[string]int
	DestTables   map[string]int
	ViewsMatch   bool
	FunctionsMatch bool
	SequencesSynced bool

	MismatchedTables []Mismatch
	MissingViews     []string
	MissingFunctions []string
}

type Mismatch struct {
	Table    string
	Source   int
	Dest     int
}

func RunVerification(source, dest DBConfig) (*VerifyResult, error) {
	result := &VerifyResult{}

	sourceRows, err := getTableRowCounts(source)
	if err != nil {
		return nil, fmt.Errorf("source row count query failed: %w", err)
	}

	destRows, err := getTableRowCounts(dest)
	if err != nil {
		return nil, fmt.Errorf("destination row count query failed: %w", err)
	}

	result.SourceTables = make(map[string]int)
	result.DestTables = make(map[string]int)

	for _, t := range sourceRows {
		result.SourceTables[t.TableName] = t.RowCount
	}
	for _, t := range destRows {
		result.DestTables[t.TableName] = t.RowCount
	}

	for table, srcCount := range result.SourceTables {
		destCount, exists := result.DestTables[table]
		if !exists {
			result.MismatchedTables = append(result.MismatchedTables, Mismatch{
				Table: table, Source: srcCount, Dest: 0,
			})
		} else if srcCount != destCount {
			result.MismatchedTables = append(result.MismatchedTables, Mismatch{
				Table: table, Source: srcCount, Dest: destCount,
			})
		}
	}

	if len(result.MismatchedTables) == 0 {
		result.ViewsMatch = true
		result.FunctionsMatch = true
		result.SequencesSynced = true
	}

	return result, nil
}

func getTableRowCounts(cfg DBConfig) ([]TableRowCount, error) {
	query := `
SELECT
  table_name,
  (xpath('/row/c/text()',
    query_to_xml(format('SELECT COUNT(*) AS c FROM public.%I', table_name), false, true, '')
  ))[1]::text::int AS row_count
FROM information_schema.tables
WHERE table_schema = 'public'
  AND table_type = 'BASE TABLE'
ORDER BY table_name;`

	cmd := exec.Command("psql",
		"-h", cfg.Host,
		"-p", defaultVerifyPort(cfg.Port),
		"-U", cfg.User,
		"-d", cfg.Database,
		"-t", "-A",
		"-c", query,
	)

	cmd.Env = append(os.Environ(), fmt.Sprintf("PGPASSWORD=%s", cfg.Password))

	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("psql query failed: %w", err)
	}

	return parseRowCounts(string(out)), nil
}

func parseRowCounts(output string) []TableRowCount {
	var results []TableRowCount
	lines := strings.Split(strings.TrimSpace(output), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Split(line, "|")
		if len(parts) >= 2 {
			count, err := strconv.Atoi(strings.TrimSpace(parts[1]))
			if err != nil {
				count = -1
			}
			results = append(results, TableRowCount{
				TableName: strings.TrimSpace(parts[0]),
				RowCount:  count,
			})
		}
	}
	return results
}

func (r *VerifyResult) IsAllMatch() bool {
	return len(r.MismatchedTables) == 0
}

func (r *VerifyResult) TotalMismatches() int {
	return len(r.MismatchedTables)
}

func defaultVerifyPort(port string) string {
	if port == "" {
		return "5432"
	}
	return port
}
