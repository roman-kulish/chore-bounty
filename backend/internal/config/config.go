package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config is the root configuration loaded from config.yaml.
type Config struct {
	App      AppConfig      `yaml:"app"`
	AI       AIConfig       `yaml:"ai"`
	Children []Child        `yaml:"children"`
	Parents  []Parent       `yaml:"parents"`
	Tasks    []TaskTemplate `yaml:"task_templates"`
}

// AppConfig holds general application settings.
type AppConfig struct {
	Name             string  `yaml:"name"`
	Currency         string  `yaml:"currency"`
	WeekDefaultAward float64 `yaml:"week_default_award"`
	WeekStart        string  `yaml:"week_start"`
}

// AIConfig holds OpenRouter / AI model settings.
type AIConfig struct {
	OpenRouterAPIKey      string `yaml:"openrouter_api_key"`
	TextModel             string `yaml:"text_model"`
	ImageModel            string `yaml:"image_model"`
	ProgressBlurbTTLHours int    `yaml:"progress_blurb_ttl_hours"`
}

// Child represents a child user.
type Child struct {
	ID             string  `yaml:"id"`
	Name           string  `yaml:"name"`
	Email          string  `yaml:"email"`
	Color          string  `yaml:"color"`
	Avatar         string  `yaml:"avatar"`
	InitialBalance float64 `yaml:"initial_balance"`
}

// Parent represents a parent user.
type Parent struct {
	Name   string `yaml:"name"`
	Email  string `yaml:"email"`
	Avatar string `yaml:"avatar"`
}

// TaskTemplate defines a recurring weekly chore.
type TaskTemplate struct {
	Name         string   `yaml:"name"`
	Description  string   `yaml:"description"`
	ApplicableTo []string `yaml:"applicable_to"` // ["all"] or child IDs
	Days         []string `yaml:"days"`           // ["all"] or day names
}

// Load reads and parses the config file at path.
// Values of the form ${VAR} are expanded from environment variables.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config: %w", err)
	}

	expanded := os.ExpandEnv(string(data))

	var cfg Config
	if err := yaml.Unmarshal([]byte(expanded), &cfg); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}

	applyDefaults(&cfg)
	return &cfg, nil
}

func applyDefaults(cfg *Config) {
	if cfg.App.Name == "" {
		cfg.App.Name = "ChoreBounty"
	}
	if cfg.App.Currency == "" {
		cfg.App.Currency = "$"
	}
	if cfg.App.WeekDefaultAward == 0 {
		cfg.App.WeekDefaultAward = 5.0
	}
	if cfg.AI.TextModel == "" {
		cfg.AI.TextModel = "openai/gpt-4o-mini"
	}
	if cfg.AI.ImageModel == "" {
		cfg.AI.ImageModel = "openai/dall-e-3"
	}
	if cfg.AI.ProgressBlurbTTLHours == 0 {
		cfg.AI.ProgressBlurbTTLHours = 6
	}
}

// LookupByEmail returns the role ("parent"|"child"), user ID, display name,
// and whether the email was found in the config.
func (c *Config) LookupByEmail(email string) (role, id, name string, found bool) {
	for _, child := range c.Children {
		if child.Email == email {
			return "child", child.ID, child.Name, true
		}
	}
	for _, parent := range c.Parents {
		if parent.Email == email {
			return "parent", parent.Email, parent.Name, true
		}
	}
	return "", "", "", false
}

// ChildByID returns the Child with the given ID, or false if not found.
func (c *Config) ChildByID(id string) (Child, bool) {
	for _, child := range c.Children {
		if child.ID == id {
			return child, true
		}
	}
	return Child{}, false
}

// ChildByEmail returns the Child with the given email, or false if not found.
func (c *Config) ChildByEmail(email string) (Child, bool) {
	for _, child := range c.Children {
		if child.Email == email {
			return child, true
		}
	}
	return Child{}, false
}
