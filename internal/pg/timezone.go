package pg

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

var SupabaseRoles = []string{
	"postgres",
	"authenticator",
	"anon",
	"authenticated",
	"service_role",
}

type TimezoneConfig struct {
	Host     string
	Port     string
	User     string
	Database string
	Password string
	Timezone string
}

func ApplyTimezone(cfg TimezoneConfig) error {
	if cfg.Timezone == "" {
		return fmt.Errorf("timezone is required")
	}

	commands := []string{
		fmt.Sprintf("ALTER DATABASE %s SET timezone TO '%s';", cfg.Database, cfg.Timezone),
	}

	for _, role := range SupabaseRoles {
		commands = append(commands,
			fmt.Sprintf("ALTER ROLE %s SET timezone TO '%s';", role, cfg.Timezone),
		)
	}

	query := strings.Join(commands, "\n")

	cmd := exec.Command("psql",
		"-h", cfg.Host,
		"-p", defaultTzPort(cfg.Port),
		"-U", cfg.User,
		"-d", cfg.Database,
		"-c", query,
	)

	cmd.Env = append(os.Environ(), fmt.Sprintf("PGPASSWORD=%s", cfg.Password))

	out, err := cmd.CombinedOutput()
	output := strings.TrimSpace(string(out))

	if err != nil {
		return fmt.Errorf("timezone config failed: %w\nOutput: %s", err, output)
	}

	return nil
}

func CheckTimezone(cfg TimezoneConfig) (string, error) {
	cmd := exec.Command("psql",
		"-h", cfg.Host,
		"-p", defaultTzPort(cfg.Port),
		"-U", cfg.User,
		"-d", cfg.Database,
		"-t", "-A",
		"-c", "SELECT NOW();",
	)

	cmd.Env = append(os.Environ(), fmt.Sprintf("PGPASSWORD=%s", cfg.Password))

	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("cannot check timezone: %w", err)
	}

	return strings.TrimSpace(string(out)), nil
}

func defaultTzPort(port string) string {
	if port == "" {
		return "5432"
	}
	return port
}
