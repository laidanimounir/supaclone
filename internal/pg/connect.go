package pg

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type ConnectionConfig struct {
	Host     string
	Port     string
	User     string
	Database string
	Password string
}

func (c ConnectionConfig) ConnectString() string {
	return fmt.Sprintf("host=%s port=%s user=%s dbname=%s sslmode=require",
		c.Host, c.Port, c.User, c.Database)
}

func TestConnection(cfg ConnectionConfig) error {
	cmd := exec.Command("psql",
		"-h", cfg.Host,
		"-p", cfg.Port,
		"-U", cfg.User,
		"-d", cfg.Database,
		"-c", "SELECT current_user, current_database(), version();",
	)

	cmd.Env = append(os.Environ(), fmt.Sprintf("PGPASSWORD=%s", cfg.Password))

	out, err := cmd.CombinedOutput()
	output := strings.TrimSpace(string(out))

	if err != nil {
		return fmt.Errorf("connection failed: %s\n%s", err.Error(), output)
	}

	if strings.Contains(output, "connection refused") {
		return fmt.Errorf("connection refused to %s:%s", cfg.Host, cfg.Port)
	}

	return nil
}
