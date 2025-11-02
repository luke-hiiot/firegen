package config

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Version    string     `yaml:"version"`
	Project    Project    `yaml:"project"`
	Paths      Paths      `yaml:"paths"`
	Generation Generation `yaml:"generation"`
}

type Project struct {
	Module string `yaml:"module"` // Go module name from go.mod
}

type Paths struct {
	ScanDirs  []string `yaml:"scan_dirs"`
	OutputDir string   `yaml:"output_dir"`
}

type Generation struct {
	Routes       RouteConfig `yaml:"routes"`
	Dependencies DepConfig   `yaml:"dependencies"`
}

type RouteConfig struct {
	Enabled    bool   `yaml:"enabled"`
	OutputFile string `yaml:"output_file"`
}

type DepConfig struct {
	Enabled    bool   `yaml:"enabled"`
	OutputFile string `yaml:"output_file"`
}

// LoadConfig loads fire.yaml from current directory or creates default config
func LoadConfig(configPath string) (*Config, error) {
	if configPath == "" {
		configPath = "firegen.yaml"
	}

	// Try to read config file
	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			// Return default config if file doesn't exist
			return createDefaultConfig(), nil
		}
		return nil, fmt.Errorf("error reading config file: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("error unmarshaling config: %w", err)
	}

	return &config, nil
}

// createDefaultConfig creates a default configuration
func createDefaultConfig() *Config {
	module, _ := detectGoModule() // Ignore error, will use empty string

	return &Config{
		Version: "1.0",
		Project: Project{
			Module: module,
		},
		Paths: Paths{
			ScanDirs:  []string{"./internal"},
			OutputDir: "./internal/api",
		},
		Generation: Generation{
			Routes: RouteConfig{
				Enabled:    true,
				OutputFile: "routes_gen.go",
			},
			Dependencies: DepConfig{
				Enabled:    true,
				OutputFile: "dependencies_gen.go",
			},
		},
	}
}

// detectGoModule reads go.mod to extract the module name
func detectGoModule() (string, error) {
	data, err := os.ReadFile("go.mod")
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", fmt.Errorf("could not read go.mod: %w", err)
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "module ") {
			return strings.TrimSpace(line[7:]), nil
		}
	}

	return "", fmt.Errorf("could not detect Go module name from go.mod")
}

// Save writes the config to a YAML file
func (c *Config) Save(path string) error {
	if path == "" {
		path = "firegen.yaml"
	}

	data, err := yaml.Marshal(c)
	if err != nil {
		return fmt.Errorf("error marshaling config: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("error writing config file: %w", err)
	}

	return nil
}