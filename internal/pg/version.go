package pg

import (
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

type Version struct {
	Major int
	Minor int
	Patch int
	Raw   string
}

func (v Version) String() string {
	return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
}

func (v Version) Compatible(other Version) bool {
	return v.Major == other.Major
}

func GetPgDumpVersion() (Version, error) {
	return getToolVersion("pg_dump")
}

func GetPsqlVersion() (Version, error) {
	return getToolVersion("psql")
}

func getToolVersion(tool string) (Version, error) {
	var zero Version

	path, err := exec.LookPath(tool)
	if err != nil {
		return zero, fmt.Errorf("%s not found in PATH: %w", tool, err)
	}

	cmd := exec.Command(path, "--version")
	out, err := cmd.Output()
	if err != nil {
		return zero, fmt.Errorf("cannot run %s --version: %w", tool, err)
	}

	output := strings.TrimSpace(string(out))
	re := regexp.MustCompile(`(\d+)\.(\d+)(?:\.(\d+))?`)
	matches := re.FindStringSubmatch(output)
	if len(matches) < 3 {
		return zero, fmt.Errorf("cannot parse %s version from: %s", tool, output)
	}

	major, _ := strconv.Atoi(matches[1])
	minor, _ := strconv.Atoi(matches[2])
	patch := 0
	if len(matches) >= 4 && matches[3] != "" {
		patch, _ = strconv.Atoi(matches[3])
	}

	return Version{Major: major, Minor: minor, Patch: patch, Raw: output}, nil
}
