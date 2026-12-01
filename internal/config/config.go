// Package config loads the runtime defaults for the CLI commands.
package config

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

//go:embed defaults.jsonc
var embeddedDefaults []byte

// FileNames lists the supported configuration file names, in order of precedence.
var FileNames = []string{".mkissues.jsonc", ".mkissues.json"}

// Template holds the defaults for the template command.
type Template struct {
	Out       string `json:"out"`
	Elaborate bool   `json:"elaborate"`
}

// Create holds the defaults for the create command.
type Create struct {
	Branch       string `json:"branch"`
	Gist         string `json:"gist"`
	CreateLabels bool   `json:"createLabels"`
	Clean        bool   `json:"clean"`
}

// Pull holds the defaults for the pull command.
type Pull struct {
	Dir   string `json:"dir"`
	Force bool   `json:"force"`
}

// Push holds the defaults for the push command.
type Push struct {
	Dir          string `json:"dir"`
	Force        bool   `json:"force"`
	CreateLabels bool   `json:"createLabels"`
	Clean        bool   `json:"clean"`
}

// Config is the merged configuration: embedded defaults overridden by the repository file.
type Config struct {
	Template Template `json:"template"`
	Create   Create   `json:"create"`
	Pull     Pull     `json:"pull"`
	Push     Push     `json:"push"`

	// Root is the directory the configuration was loaded for.
	Root string `json:"-"`
}

// ResolveDir anchors a relative configured directory at Root.
func (c Config) ResolveDir(dir string) string {
	if dir == "" || filepath.IsAbs(dir) || c.Root == "" {
		return dir
	}
	return filepath.Join(c.Root, dir)
}

// Defaults returns the configuration embedded in the binary.
func Defaults() Config {
	var cfg Config
	if err := parse(embeddedDefaults, &cfg); err != nil {
		panic(fmt.Sprintf("invalid embedded defaults: %v", err))
	}
	return cfg
}

// Load returns the embedded defaults overridden by the configuration file in
// the repository root (or the current directory outside a repository), if any.
// On error the embedded defaults are returned together with the error.
func Load() (Config, error) {
	root, err := os.Getwd()
	if err != nil {
		return Defaults(), nil
	}
	if output, gitErr := exec.Command("git", "rev-parse", "--show-toplevel").Output(); gitErr == nil {
		root = strings.TrimSpace(string(output))
	}
	return LoadFrom(root)
}

// LoadFrom is like Load but reads the configuration file from the given directory.
func LoadFrom(root string) (Config, error) {
	cfg := defaultsFor(root)
	for _, name := range FileNames {
		path := filepath.Join(root, name)
		// #nosec G304 -- path is a fixed file name beneath the repository root
		data, err := os.ReadFile(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return defaultsFor(root), fmt.Errorf("read %s: %w", name, err)
		}
		if err := parse(data, &cfg); err != nil {
			return defaultsFor(root), fmt.Errorf("parse %s: %w", name, err)
		}
		break
	}
	return cfg, nil
}

func defaultsFor(root string) Config {
	cfg := Defaults()
	cfg.Root = root
	return cfg
}

func parse(data []byte, cfg *Config) error {
	return json.Unmarshal(stripComments(data), cfg)
}

// stripComments removes // and /* */ comments and trailing commas outside of strings.
func stripComments(data []byte) []byte {
	out := make([]byte, 0, len(data))
	inString := false
	for i := 0; i < len(data); i++ {
		c := data[i]
		switch {
		case inString:
			out = append(out, c)
			if c == '\\' && i+1 < len(data) {
				i++
				out = append(out, data[i])
			} else if c == '"' {
				inString = false
			}
		case c == '"':
			inString = true
			out = append(out, c)
		case c == '/' && i+1 < len(data) && data[i+1] == '/':
			for i < len(data) && data[i] != '\n' {
				i++
			}
			out = append(out, '\n')
		case c == '/' && i+1 < len(data) && data[i+1] == '*':
			i += 2
			for i+1 < len(data) && !(data[i] == '*' && data[i+1] == '/') {
				i++
			}
			i++
			out = append(out, ' ')
		default:
			out = append(out, c)
		}
	}
	return removeTrailingCommas(out)
}

func removeTrailingCommas(data []byte) []byte {
	out := make([]byte, 0, len(data))
	inString := false
	for i := 0; i < len(data); i++ {
		c := data[i]
		if inString {
			out = append(out, c)
			if c == '\\' && i+1 < len(data) {
				i++
				out = append(out, data[i])
			} else if c == '"' {
				inString = false
			}
			continue
		}
		if c == '"' {
			inString = true
		}
		if c == ',' {
			j := i + 1
			for j < len(data) && (data[j] == ' ' || data[j] == '\t' || data[j] == '\n' || data[j] == '\r') {
				j++
			}
			if j < len(data) && (data[j] == '}' || data[j] == ']') {
				continue
			}
		}
		out = append(out, c)
	}
	return out
}
