# GitHub Commits API Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A minimal containerized Go API that reads `messages.yaml` and `repos.yaml` and returns a JSON object with the message plus the latest commit hash and date for each listed GitHub repo.

**Architecture:** Single-file Go program (`main.go`, package `main`) with one dependency (`gopkg.in/yaml.v3`). On each HTTP request to `GET /`, the handler reads the in-memory config and makes one live `GET https://api.github.com/repos/{owner}/{repo}/commits?per_page=1` call per repo (first item = latest commit on default branch). Per-repo failures are collected in an `errors` map and never abort the whole response. A multi-stage Dockerfile produces a small static binary on Alpine.

**Tech Stack:** Go 1.26 (local toolchain is go1.26.5), `gopkg.in/yaml.v3`, `net/http` stdlib, Docker multi-stage build (`golang:alpine` → `alpine:latest`).

## Global Constraints

- Only dependency: `gopkg.in/yaml.v3`.
- Config files `messages.yaml` and `repos.yaml` are loaded by filename from the current working directory at startup; malformed/missing files → log and exit non-zero.
- Response shape (object keyed by repo name, exactly):

```json
{
  "message": "...",
  "repos": { "owner/repo1": { "hash": "...", "date": "..." } },
  "errors": { "owner/broken": "reason" }
}
```

- `errors` is omitted when empty (`omitempty`).
- HTTP server on port `8080`, overridable via `PORT` env var.
- No GitHub auth support. `User-Agent` header required by GitHub API.
- Git repository is initialized in Task 1; every task ends with a commit.

---
---

### Task 1: Scaffold, git init, and config parsing (TDD)

**Files:**
- Create: `go.mod`
- Create: `messages.yaml`
- Create: `repos.yaml`
- Create: `.gitignore`
- Create: `main.go` (config-parsing portion + stub main)
- Test: `main_test.go` (config tests only)

**Interfaces:**
- Consumes: nothing.
- Produces: `type Config struct { Message string; Repos []string }`; `func loadConfig(msgPath, reposPath string) (Config, error)` — used by Task 3's `main()`.

- [ ] **Step 1: Verify toolchain**

Run: `go version`
Expected: `go version go1.26.5 darwin/arm64` (or any go ≥ 1.23; adapt the `go 1.26` directive in go.mod if older).

- [ ] **Step 2: Create `go.mod`, sample config files, and `.gitignore`**

Create `go.mod`:
```
module commits-api

go 1.26
```

Create `messages.yaml`:
```yaml
message: Welcome to the commit dashboard!
```

Create `repos.yaml`:
```yaml
repos:
  - octocat/Hello-World
  - golang/go
```

Create `.gitignore`:
```
app
```

- [ ] **Step 3: Write the failing config tests**

Create `main_test.go`:
```go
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
```

- [ ] **Step 4: Run tests to verify they fail**

Run: `go test ./...`
Expected: FAIL — build error: `undefined: loadConfig`.

- [ ] **Step 5: Implement config parsing in `main.go`**

Create `main.go`:
```go
package main

import (
	"fmt"
	"log"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Message string
	Repos   []string
}

func loadConfig(msgPath, reposPath string) (Config, error) {
	msg, err := readMessage(msgPath)
	if err != nil {
		return Config{}, err
	}
	repos, err := readRepos(reposPath)
	if err != nil {
		return Config{}, err
	}
	return Config{Message: msg, Repos: repos}, nil
}

func readMessage(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	var m struct {
		Message string `yaml:"message"`
	}
	if err := yaml.Unmarshal(raw, &m); err != nil {
		return "", fmt.Errorf("parse %s: %w", path, err)
	}
	return m.Message, nil
}

func readRepos(path string) ([]string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var r struct {
		Repos []string `yaml:"repos"`
	}
	if err := yaml.Unmarshal(raw, &r); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return r.Repos, nil
}

func main() {
	cfg, err := loadConfig("messages.yaml", "repos.yaml")
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	log.Printf("config loaded: message=%q, %d repos", cfg.Message, len(cfg.Repos))
}
```

- [ ] **Step 6: Fetch dependency and run tests**

Run: `go mod tidy && go test ./...`
Expected: PASS (3 tests).

- [ ] **Step 7: Commit**

Run:
```bash
git init -b main
git add go.mod go.sum messages.yaml repos.yaml .gitignore main.go main_test.go
git commit -m "feat: scaffold project with yaml config loading"
```

---

### Task 2: GitHub commit fetcher (TDD with httptest)

**Files:**
- Modify: `main.go` (add fetcher types; imports gain `encoding/json`, `io`, `net/http`, `strings`, `time`)
- Test: `main_test.go` (append fetcher tests)

**Interfaces:**
- Consumes: nothing from Task 1.
- Produces: `type commitInfo struct { Hash string \`json:"hash"\`; Date string \`json:"date"\` }`; `type fetcher interface { GetCommit(owner, repo string) (commitInfo, error) }`; `type gitHubFetcher struct { baseURL string; client *http.Client }` with method `GetCommit`; `func splitRepo(repo string) (owner, name string, err error)` — all consumed by Task 3's handler.

- [ ] **Step 1: Write the failing fetcher tests**

Append to `main_test.go`:
```go
import (
	"fmt"
	"net/http"
	"net/http/httptest"
)
```

(merge into the existing import block) and append:
```go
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
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./...`
Expected: FAIL — build error: `undefined: gitHubFetcher` / `undefined: splitRepo`.

- [ ] **Step 3: Implement the fetcher**

Replace the import block of `main.go` with:
```go
import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)
```

Append to `main.go`:
```go
type commitInfo struct {
	Hash string `json:"hash"`
	Date string `json:"date"`
}

type fetcher interface {
	GetCommit(owner, repo string) (commitInfo, error)
}

type gitHubFetcher struct {
	baseURL string
	client  *http.Client
}

func (f *gitHubFetcher) GetCommit(owner, repo string) (commitInfo, error) {
	url := fmt.Sprintf("%s/repos/%s/%s/commits?per_page=1", f.baseURL, owner, repo)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return commitInfo{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "commits-api")
	resp, err := f.client.Do(req)
	if err != nil {
		return commitInfo{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 256))
		return commitInfo{}, fmt.Errorf("github returned %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}
	var commits []struct {
		SHA    string `json:"sha"`
		Commit struct {
			Committer struct {
				Date string `json:"date"`
			} `json:"committer"`
		} `json:"commit"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&commits); err != nil {
		return commitInfo{}, fmt.Errorf("decode commits: %w", err)
	}
	if len(commits) == 0 {
		return commitInfo{}, fmt.Errorf("no commits found for %s/%s", owner, repo)
	}
	return commitInfo{Hash: commits[0].SHA, Date: commits[0].Commit.Committer.Date}, nil
}

func splitRepo(repo string) (string, string, error) {
	parts := strings.Split(repo, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("invalid repo %q, expected owner/name", repo)
	}
	return parts[0], parts[1], nil
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./...`
Expected: PASS (6 tests).

- [ ] **Step 5: Commit**

```bash
git add main.go main_test.go
git commit -m "feat: fetch latest commit from GitHub API"
```

---

### Task 3: HTTP handler, response shape, and wiring main (TDD)

**Files:**
- Modify: `main.go` (add handler types; replace `main()`)
- Test: `main_test.go` (append handler test)

**Interfaces:**
- Consumes: `Config`, `fetcher`, `commitInfo`, `splitRepo` from Tasks 1–2.
- Produces: `type apiResponse struct { Message string \`json:"message"\`; Repos map[string]commitInfo \`json:"repos"\`; Errors map[string]string \`json:"errors,omitempty"\` }`; `func handler(cfg Config, f fetcher) http.HandlerFunc`.

- [ ] **Step 1: Write the failing handler test**

Append to `main_test.go`:
```go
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
```

(Add `"encoding/json"` to the `main_test.go` import block.)

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./...`
Expected: FAIL — build error: `undefined: handler`.

- [ ] **Step 3: Implement the handler and wire `main()`**

Append to `main.go`:
```go
type apiResponse struct {
	Message string                `json:"message"`
	Repos   map[string]commitInfo `json:"repos"`
	Errors  map[string]string     `json:"errors,omitempty"`
}

func handler(cfg Config, f fetcher) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		resp := apiResponse{
			Message: cfg.Message,
			Repos:   make(map[string]commitInfo, len(cfg.Repos)),
		}
		for _, repo := range cfg.Repos {
			owner, name, err := splitRepo(repo)
			if err != nil {
				recordErr(&resp, repo, err)
				continue
			}
			info, err := f.GetCommit(owner, name)
			if err != nil {
				recordErr(&resp, repo, err)
				continue
			}
			resp.Repos[repo] = info
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			log.Printf("encode response: %v", err)
		}
	}
}

func recordErr(resp *apiResponse, repo string, err error) {
	if resp.Errors == nil {
		resp.Errors = make(map[string]string)
	}
	resp.Errors[repo] = err.Error()
}
```

Replace the existing `main()` in `main.go` with:
```go
func main() {
	cfg, err := loadConfig("messages.yaml", "repos.yaml")
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	f := &gitHubFetcher{
		baseURL: "https://api.github.com",
		client:  &http.Client{Timeout: 10 * time.Second},
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := ":" + port
	log.Printf("listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, handler(cfg, f)))
}
```

- [ ] **Step 4: Run tests, vet, and build**

Run: `go test ./... && go vet ./... && go build -o app .`
Expected: PASS (7 tests), vet clean, build succeeds.

- [ ] **Step 5: Manual smoke test against real GitHub**

Run:
```bash
./app &
sleep 1
curl -s localhost:8080
kill %1
```
Expected: JSON with `message` from `messages.yaml` and 2 repo entries (keys `octocat/Hello-World`, `golang/go`) each with non-empty `hash` and `date`. (If rate-limited, entries appear in `errors` — that is acceptable behavior, not a failure.)

- [ ] **Step 6: Commit**

```bash
git add main.go main_test.go
git commit -m "feat: serve message and latest commits over HTTP"
```

---

### Task 4: Dockerfile and container verification

**Files:**
- Create: `Dockerfile`

**Interfaces:**
- Consumes: everything from Tasks 1–3; config files by relative filename from the working directory.
- Produces: runnable image `commits-api` listening on 8080.

- [ ] **Step 1: Write the Dockerfile**

Create `Dockerfile`:
```dockerfile
FROM golang:alpine AS build
WORKDIR /src
COPY . .
RUN go mod tidy
RUN CGO_ENABLED=0 go build -o /app .

FROM alpine:latest
RUN apk add --no-cache ca-certificates
WORKDIR /srv
COPY --from=build /app /srv/app
COPY messages.yaml repos.yaml /srv/
EXPOSE 8080
CMD ["/srv/app"]
```

- [ ] **Step 2: Build the image**

Run: `docker build -t commits-api .`
Expected: builds successfully; final image small (alpine + static binary).

- [ ] **Step 3: Run and verify in container**

Run:
```bash
docker run --rm -d --name commits-api -p 8080:8080 commits-api
sleep 2
curl -s localhost:8080
docker stop commits-api
```
Expected: JSON response with `message`, `repos` (2 entries), optional `errors`.

- [ ] **Step 4: Commit**

```bash
git add Dockerfile
git commit -m "feat: add multi-stage Dockerfile"
```

---

## Self-Review Notes

- Spec coverage: message display (Task 1 + 3), repo list → live GitHub fetch (Task 2), response shape with errors map (Task 3), Dockerfile with configs baked in (Task 4), PORT env (Task 3), fail-fast config (Task 1). All spec requirements mapped.
- No placeholders; all code blocks complete.
- Type consistency: `Config`, `commitInfo`, `fetcher.GetCommit(owner, repo string) (commitInfo, error)`, `handler(cfg Config, f fetcher) http.HandlerFunc`, `apiResponse` field names consistent across Tasks 2–3.
