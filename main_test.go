package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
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

func TestGitHubFetcher(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/octocat/Hello-World/commits" {
			t.Errorf("path = %s, want /repos/octocat/Hello-World/commits", r.URL.Path)
		}
		if r.URL.Query().Get("per_page") != "1" {
			t.Errorf("per_page = %q, want 1", r.URL.Query().Get("per_page"))
		}
		if r.Header.Get("User-Agent") == "" {
			t.Error("User-Agent header missing")
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `[{"sha":"abc123","commit":{"committer":{"date":"2026-01-01T00:00:00Z"}}}]`)
	}))
	defer srv.Close()
	f := &gitHubFetcher{baseURL: srv.URL, client: srv.Client()}
	info, err := f.GetCommit("octocat", "Hello-World")
	if err != nil {
		t.Fatalf("GetCommit: %v", err)
	}
	if info.Hash != "abc123" || info.Date != "2026-01-01T00:00:00Z" {
		t.Errorf("info = %+v, want hash=abc123 date=2026-01-01T00:00:00Z", info)
	}
}

func TestGitHubFetcherHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "rate limited", http.StatusForbidden)
	}))
	defer srv.Close()
	f := &gitHubFetcher{baseURL: srv.URL, client: srv.Client()}
	if _, err := f.GetCommit("o", "r"); err == nil {
		t.Fatal("expected error on 403")
	}
}

func TestSplitRepo(t *testing.T) {
	tests := []struct {
		in    string
		ok    bool
		owner string
		name  string
	}{
		{"octocat/Hello-World", true, "octocat", "Hello-World"},
		{"o", false, "", ""},
		{"a/b/c", false, "", ""},
		{"/c", false, "", ""},
	}
	for _, tc := range tests {
		owner, name, err := splitRepo(tc.in)
		if tc.ok && (err != nil || owner != tc.owner || name != tc.name) {
			t.Errorf("%q: got %s/%s, err=%v", tc.in, owner, name, err)
		}
		if !tc.ok && err == nil {
			t.Errorf("%q: expected error, got owner=%s name=%s", tc.in, owner, name)
		}
	}
}

type fakeFetcher struct{}

func (fakeFetcher) GetCommit(owner, repo string) (commitInfo, error) {
	if owner == "broken" {
		return commitInfo{}, fmt.Errorf("boom")
	}
	return commitInfo{Hash: "h-" + owner + "-" + repo, Date: "2026-01-01T00:00:00Z"}, nil
}

func TestHandler(t *testing.T) {
	cfg := Config{Message: "hi", Repos: []string{"octocat/Hello-World", "broken/repo", "not-a-repo-format"}}
	h := handler(cfg, fakeFetcher{})
	rec := httptest.NewRecorder()
	h(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	var got apiResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.Message != "hi" {
		t.Errorf("Message = %q, want hi", got.Message)
	}
	if len(got.Repos) != 1 {
		t.Errorf("Repos = %+v, want exactly 1 entry", got.Repos)
	}
	key := "octocat/Hello-World"
	if got.Repos[key].Hash != "h-octocat-Hello-World" {
		t.Errorf("Repos[%q] = %+v", key, got.Repos[key])
	}
	if len(got.Errors) != 2 {
		t.Errorf("Errors = %+v, want 2 entries", got.Errors)
	}
}
