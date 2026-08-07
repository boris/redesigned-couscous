package main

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
