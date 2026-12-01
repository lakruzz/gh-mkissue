package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaults(t *testing.T) {
	got := Defaults()
	if got.Pull.Dir != ".issues" || got.Push.Dir != ".issues" || got.Template.Out != ".issues/template.issue.md" || got.Create.Branch != "main" || !got.Push.CreateLabels {
		t.Fatalf("unexpected defaults: %+v", got)
	}
}

func TestLoadFrom(t *testing.T) {
	tests := []struct {
		name    string
		file    string
		content string
		check   func(Config) bool
		wantErr bool
	}{
		{"no file", "", "", func(c Config) bool { return c.Pull.Dir == ".issues" }, false},
		{"jsonc override", ".mkissues.jsonc", "{\n // c\n \"pull\": {\"dir\": \"drafts\", /* x */ \"force\": true,},\n \"create\": {\"gist\": null}\n}", func(c Config) bool {
			return c.Pull.Dir == "drafts" && c.Pull.Force && c.Push.Dir == ".issues" && c.Create.Branch == "main"
		}, false},
		{"json override", ".mkissues.json", `{"push":{"dir":"url//x"}}`, func(c Config) bool { return c.Push.Dir == "url//x" }, false},
		{"invalid", ".mkissues.json", `{`, nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if tt.file != "" {
				if err := os.WriteFile(filepath.Join(dir, tt.file), []byte(tt.content), 0600); err != nil {
					t.Fatal(err)
				}
			}
			got, err := LoadFrom(dir)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.check != nil && !tt.check(got) {
				t.Fatalf("unexpected config: %+v", got)
			}
		})
	}
}
