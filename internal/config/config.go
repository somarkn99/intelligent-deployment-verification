package config

import "time"

type Config struct {
	Version      int          `yaml:"version"`
	Project      Project      `yaml:"project"`
	Checks       Checks       `yaml:"checks"`
	Verification Verification `yaml:"verification"`
	Thresholds   Thresholds   `yaml:"thresholds"`
}

type Project struct {
	Name        string `yaml:"name"`
	Environment string `yaml:"environment"`
}

type Checks struct {
	HTTP []HTTPCheck `yaml:"http"`
}

type HTTPCheck struct {
	Name           string        `yaml:"name"`
	URL            string        `yaml:"url"`
	Method         string        `yaml:"method"`
	ExpectedStatus int           `yaml:"expected_status"`
	Timeout        time.Duration `yaml:"timeout"`
}

type Verification struct {
	Samples  int           `yaml:"samples"`
	Interval time.Duration `yaml:"interval"`
	Warmup   time.Duration `yaml:"warmup"`
}

type Thresholds struct {
	ResponseTimeIncreasePercent float64 `yaml:"response_time_increase_percent"`
	ErrorRateIncreasePP         float64 `yaml:"error_rate_increase_pp"`
}
