package config

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strings"
)

func (c *Config) Validate() error {
	var errs []error

	if c.Version != 1 {
		errs = append(errs, errors.New(
			"version: only version 1 is supported",
		))
	}

	if strings.TrimSpace(c.Project.Name) == "" {
		errs = append(errs, errors.New(
			"project.name: required",
		))
	}

	if strings.TrimSpace(c.Project.Environment) == "" {
		errs = append(errs, errors.New(
			"project.environment: required",
		))
	}

	if len(c.Checks.HTTP) == 0 {
		errs = append(errs, errors.New(
			"checks.http: at least one check is required",
		))
	}

	names := make(map[string]struct{})

	for i, check := range c.Checks.HTTP {
		prefix := fmt.Sprintf("checks.http[%d]", i)

		name := strings.TrimSpace(check.Name)

		if name == "" {
			errs = append(errs,
				fmt.Errorf("%s.name: required", prefix))
		} else if _, exists := names[name]; exists {
			errs = append(errs,
				fmt.Errorf("%s.name: duplicate name %q", prefix, name))
		} else {
			names[name] = struct{}{}
		}

		u, err := url.Parse(check.URL)

		if err != nil || u.Hostname() == "" ||
			(u.Scheme != "http" && u.Scheme != "https") {
			errs = append(errs,
				fmt.Errorf("%s.url: invalid HTTP or HTTPS URL", prefix))
		}

		switch check.Method {
		case http.MethodGet, http.MethodHead:
		default:
			errs = append(errs,
				fmt.Errorf("%s.method: must be GET or HEAD", prefix))
		}

		if check.ExpectedStatus < 100 || check.ExpectedStatus > 599 {
			errs = append(errs,
				fmt.Errorf("%s.expected_status: must be between 100 and 599", prefix))
		}

		if check.Timeout <= 0 {
			errs = append(errs,
				fmt.Errorf("%s.timeout: must be greater than zero", prefix))
		}
	}

	if c.Verification.Samples <= 0 {
		errs = append(errs, errors.New(
			"verification.samples: must be greater than zero",
		))
	}

	if c.Verification.Interval <= 0 {
		errs = append(errs, errors.New(
			"verification.interval: must be greater than zero",
		))
	}

	if c.Verification.Warmup < 0 {
		errs = append(errs, errors.New(
			"verification.warmup: cannot be negative",
		))
	}

	responseTime := c.Thresholds.ResponseTimeIncreasePercent

	if math.IsNaN(responseTime) ||
		math.IsInf(responseTime, 0) ||
		responseTime < 0 {
		errs = append(errs, errors.New(
			"thresholds.response_time_increase_percent: must be finite and non-negative",
		))
	}

	errorRate := c.Thresholds.ErrorRateIncreasePP

	if math.IsNaN(errorRate) ||
		math.IsInf(errorRate, 0) ||
		errorRate < 0 || errorRate > 100 {
		errs = append(errs, errors.New(
			"thresholds.error_rate_increase_pp: must be between 0 and 100",
		))
	}

	return errors.Join(errs...)
}
