package checks

import "time"

type Status string

const (
	StatusPass  Status = "PASS"
	StatusFail  Status = "FAIL"
	StatusError Status = "ERROR"
)

type Result struct {
	Name           string        `json:"name"`
	URL            string        `json:"url"`
	Status         Status        `json:"status"`
	ExpectedStatus int           `json:"expected_status"`
	ActualStatus   int           `json:"actual_status"`
	Duration       time.Duration `json:"duration_ns"`
	Error          string        `json:"error,omitempty"`
	Timestamp      time.Time     `json:"timestamp"`
}
