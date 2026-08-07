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