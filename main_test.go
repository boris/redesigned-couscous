package main

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTemp(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadConfig(t *testing.T) {
	msg := writeTemp(t, "messages.yaml", "message: hello world\n")
	repos := writeTemp(t, "repos.yaml", "repos:\n  - octocat/Hello-World\n  - golang/go\n")
	cfg, err := loadConfig(msg, repos)
	if err != nil {
		t.Fatalf("loadConfig: %v", err)
	}
	if cfg.Message != "hello world" {
		t.Errorf("Message = %q, want %q", cfg.Message, "hello world")
	}
	want := []string{"octocat/Hello-World", "golang/go"}
	if len(cfg.Repos) != 2 || cfg.Repos[0] != want[0] || cfg.Repos[1] != want[1] {
		t.Errorf("Repos = %v, want %v", cfg.Repos, want)
	}
}

func TestLoadConfigMalformedYAML(t *testing.T) {
	msg := writeTemp(t, "messages.yaml", "message: [unclosed\n")
	repos := writeTemp(t, "repos.yaml", "repos:\n  - a/b\n")
	if _, err := loadConfig(msg, repos); err == nil {
		t.Fatal("expected error for malformed messages.yaml")
	}
}

func TestLoadConfigMissingFile(t *testing.T) {
	msg := writeTemp(t, "messages.yaml", "message: hi\n")
	if _, err := loadConfig(msg, filepath.Join(t.TempDir(), "nope.yaml")); err == nil {
		t.Fatal("expected error for missing repos file")
	}
}
