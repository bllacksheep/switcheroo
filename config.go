package main

import (
	"gopkg.in/yaml.v3"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
)

const configYaml string = "~/.switcheroo.yaml"

// default switcheroo AppDir can be overwritten in ~/.switcheroo.yaml
const gitConfigs = "~/.local/share/switcheroo"

type Credential struct {
	Name   string `yaml:"name"`
	Helper string `yaml:"helper"`
}

type Alias struct {
	Name        string       `yaml:"name"`
	Account     string       `yaml:"account"`
	Email       string       `yaml:"email"`
	SigningKey  string       `yaml:"signingkey,omitempty"`
	Credentials []Credential `yaml:"credentials,omitempty"`
	Deafult     bool         `yaml:"default"`
}

type Config struct {
	Switcheroo struct {
		GitConfigs string  `yaml:"gitconfigs,omitempty"`
		Aliases    []Alias `yaml:"aliases"`
	} `yaml:"switcheroo"`
}

func expandPath(path string) (string, error) {
	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, path[2:]), nil
	}
	return path, nil
}

func newConfig() (*Config, error) {
	config := &Config{}

	switcherooConfigFilePath, err := expandPath(configYaml)
	cf, err := os.ReadFile(switcherooConfigFilePath)

	if err != nil {
		return nil, err
	}

	if err := yaml.Unmarshal(cf, &config); err != nil {
		return nil, err
	}

	return config, nil
}

func simpleLexer(label string) (string, bool) {
	scannedLabel := label
	valid := false

	if label[0] == '$' {
		if label[1] != '{' {
			return "", valid
		}

		scannedLabel = label[2:]

		if label[len(label)-1] != '}' {
			return "", valid
		}

		scannedLabel = scannedLabel[:len(scannedLabel)-1]

		if strings.HasPrefix(scannedLabel, "{") || strings.HasSuffix(scannedLabel, "}") {
			return "", valid
		}

		valid = true
	}
	return scannedLabel, valid
}

func validateConfig() (*Config, error) {
	slog.Debug("main.go", "main", "validating config")

	config, err := newConfig()

	if err != nil {
		return nil, err
	}

	var ok bool
	
	// only 3 fields take env vars, if ok is true was scanned and is valid
	// replace alias name in this case with value of env lookup
	for _, alias := range config.Switcheroo.Aliases {
		if alias.Name, ok = simpleLexer(alias.Name); ok {
			alias.Name = os.Getenv(alias.Name)
		}

		if alias.Account, ok = simpleLexer(alias.Account); ok {
			alias.Account = os.Getenv(alias.Account)
		}

		if alias.Email, ok = simpleLexer(alias.Email); ok {
			alias.Email = os.Getenv(alias.Email)
		}
	}

	if config.Switcheroo.GitConfigs == "" {
		config.Switcheroo.GitConfigs, err = expandPath(gitConfigs)
	} else {
		config.Switcheroo.GitConfigs, err = expandPath(config.Switcheroo.GitConfigs)
	}

	if err != nil {
		return nil, err
	}

	return config, nil
}
