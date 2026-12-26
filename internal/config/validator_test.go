package config

import (
	"math"
	"strings"
	"testing"
	"time"
)

func validConfig() Config {
	return Config{
		Version: 1,
		Project: Project{
			Name:        "test-api",
			Environment: "staging",
		},
		Checks: Checks{
			HTTP: []HTTPCheck{
				{
					Name:           "health",
					URL:            "https://example.com/health",
					Method:         "GET",
					ExpectedStatus: 200,
					Timeout:        5 * time.Second,
				},
			},
		},
		Verification: Verification{
			Samples:  10,
			Interval: 3 * time.Second,
			Warmup:   15 * time.Second,
		},
		Thresholds: Thresholds{
			ResponseTimeIncreasePercent: 30,
			ErrorRateIncreasePP:         2,
		},
	}
}

func TestValidateValidConfig(t *testing.T) {
	cfg := validConfig()

	if err := cfg.Validate(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateInvalidConfig(t *testing.T) {
	tests := []struct {
		name     string
		modify   func(*Config)
		expected string
	}{
		{
			"unsupported version",
			func(c *Config) { c.Version = 2 },
			"version",
		},
		{
			"empty project name",
			func(c *Config) { c.Project.Name = " " },
			"project.name",
		},
		{
			"empty environment",
			func(c *Config) { c.Project.Environment = "" },
			"project.environment",
		},
		{
			"missing checks",
			func(c *Config) { c.Checks.HTTP = nil },
			"checks.http",
		},
		{
			"empty check name",
			func(c *Config) { c.Checks.HTTP[0].Name = "" },
			".name",
		},
		{
			"duplicate check name",
			func(c *Config) {
				c.Checks.HTTP = append(c.Checks.HTTP, c.Checks.HTTP[0])
			},
			"duplicate name",
		},
		{
			"invalid url",
			func(c *Config) { c.Checks.HTTP[0].URL = "invalid" },
			".url",
		},
		{
			"unsupported protocol",
			func(c *Config) { c.Checks.HTTP[0].URL = "ftp://example.com" },
			".url",
		},
		{
			"invalid method",
			func(c *Config) { c.Checks.HTTP[0].Method = "POST" },
			".method",
		},
		{
			"invalid status",
			func(c *Config) { c.Checks.HTTP[0].ExpectedStatus = 900 },
			"expected_status",
		},
		{
			"negative timeout",
			func(c *Config) { c.Checks.HTTP[0].Timeout = -time.Second },
			"timeout",
		},
		{
			"zero samples",
			func(c *Config) { c.Verification.Samples = 0 },
			"samples",
		},
		{
			"zero interval",
			func(c *Config) { c.Verification.Interval = 0 },
			"interval",
		},
		{
			"negative warmup",
			func(c *Config) { c.Verification.Warmup = -time.Second },
			"warmup",
		},
		{
			"negative response threshold",
			func(c *Config) {
				c.Thresholds.ResponseTimeIncreasePercent = -1
			},
			"response_time",
		},
		{
			"invalid error threshold",
			func(c *Config) {
				c.Thresholds.ErrorRateIncreasePP = 101
			},
			"error_rate",
		},
		{
			"NaN threshold",
			func(c *Config) {
				c.Thresholds.ResponseTimeIncreasePercent = math.NaN()
			},
			"response_time",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validConfig()
			tt.modify(&cfg)

			err := cfg.Validate()

			if err == nil {
				t.Fatal("expected validation error")
			}

			if !strings.Contains(err.Error(), tt.expected) {
				t.Errorf("expected %q, got %v", tt.expected, err)
			}
		})
	}
}
