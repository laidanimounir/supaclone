package sanitize

import (
	"fmt"
	"os"
	"regexp"

	"gopkg.in/yaml.v3"
)

type Pattern struct {
	Pattern string `yaml:"pattern"`
	Reason  string `yaml:"reason"`
}

type PatternsConfig struct {
	RemoveLines []Pattern `yaml:"remove_lines"`
}

func LoadPatterns(configPath string) (*PatternsConfig, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("cannot read sanitize config %s: %w", configPath, err)
	}

	var config PatternsConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("cannot parse sanitize config: %w", err)
	}

	if len(config.RemoveLines) == 0 {
		return nil, fmt.Errorf("no sanitize patterns found in %s", configPath)
	}

	return &config, nil
}

func LoadDefaultPatterns() (*PatternsConfig, error) {
	candidates := []string{
		"config/sanitize-patterns.yaml",
		"../config/sanitize-patterns.yaml",
	}

	for _, path := range candidates {
		if _, err := os.Stat(path); err == nil {
			return LoadPatterns(path)
		}
	}

	return nil, fmt.Errorf("sanitize-patterns.yaml not found in config/")
}

func (c *PatternsConfig) Compile() ([]*regexp.Regexp, error) {
	var compiled []*regexp.Regexp
	for _, p := range c.RemoveLines {
		re, err := regexp.Compile(p.Pattern)
		if err != nil {
			return nil, fmt.Errorf("invalid pattern %q: %w", p.Pattern, err)
		}
		compiled = append(compiled, re)
	}
	return compiled, nil
}
