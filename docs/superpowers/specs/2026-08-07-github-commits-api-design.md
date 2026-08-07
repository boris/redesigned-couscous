# GitHub Commits API — Design

Date: 2026-08-07
Status: Approved by user

## Purpose

A minimal containerized Go API that reads two YAML config files and returns, per request, a message plus the latest commit hash and date for a list of public GitHub repositories.

## Requirements

- `messages.yaml`: contains `message: "..."` — displayed at the top of the response.
- `repos.yaml`: contains `repos: ["owner/repo1", "owner/repo2", ...]` — list of public GitHub repos.
- Live per-request GitHub fetch: no cache, no auth token.
- Response shape (JSON, object keyed by repo name):

```json
{
  "message": "the content of messages.yaml",
  "repos": {
    "owner/repo1": { "hash": "latest sha", "date": "latest commit date" },
    "owner/repo2": { "hash": "latest sha", "date": "latest commit date" }
  }
}
```

## Architecture

- Language: Go, single package, one file (`main.go`).
- Only dependency: `gopkg.in/yaml.v3`.
- HTTP server on port `8080` (overridable via `PORT` env var).
- Endpoint: `GET /`.

### Components

1. **Config loader** — parses `messages.yaml` and `repos.yaml` from the working directory at startup; fails fast (exit non-zero) on malformed YAML or missing files.
2. **Handler** — for each request: reads config, then for each repo calls `GET https://api.github.com/repos/{owner}/{repo}/commits` (first item = latest commit on default branch), extracting `.sha` and `.commit.committer.date`.
3. **GitHub client** — uses `net/http` with a timeout (10s), sends `Accept: application/vnd.github+json` and `User-Agent` headers.

### Error handling

- Config parse error at startup → log and exit.
- Per-repo GitHub failure (404, rate limit, network) → skip that repo, collect message in `"errors"` map in the response; other repos still served.
- If `repos.yaml` is empty or all repos fail → `repos` is `{}`, errors populated.

### Response errors field

```json
{ "message": "...", "repos": { "...": { "hash": "...", "date": "..." } }, "errors": { "owner/broken": "reason" } }
```

## Dockerfile

- Multi-stage:
  - Stage 1: `golang:alpine` (latest), `go mod tidy`, `go build` → static binary.
  - Stage 2: minimal runtime image (alpine or distroless), `COPY` binary, `COPY` `messages.yaml` and `repos.yaml`.
- `EXPOSE 8080`, `CMD ["./app"]`.
- Config files embedded at build time; users can override via volume mount.

## Testing

- Unit test for config parsing (valid + malformed YAML).
- Unit test for response JSON shape using a stub HTTP server (`httptest`) replacing the real GitHub client.
- Verify `go vet`, `go test`, and `docker build` locally.

## Known trade-offs (accepted)

- Live fetch per request with no auth → GitHub unauthenticated rate limit (~60 req/hr/IP). Large repo lists or heavy traffic will hit 429s; those repos appear in `errors`.
- Date format is GitHub's `commit.committer.date` (RFC 3339), returned as-is.
