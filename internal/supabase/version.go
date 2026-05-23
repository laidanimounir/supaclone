package supabase

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func GetServerVersion(cfg ServerCheckConfig) (string, error) {
	cmd := exec.Command("psql",
		"-h", cfg.Host,
		"-p", cfg.Port,
		"-U", cfg.User,
		"-d", cfg.Database,
		"-t", "-A",
		"-c", "SHOW server_version;",
	)

	cmd.Env = append(os.Environ(), fmt.Sprintf("PGPASSWORD=%s", cfg.Password))

	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("cannot query server version: %w", err)
	}

	return strings.TrimSpace(string(out)), nil
}

type ServerCheckConfig struct {
	Host     string
	Port     string
	User     string
	Database string
	Password string
}
