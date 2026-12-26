package checks

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/somarkn99/intelligent-deployment-verification/internal/config"
)

type HTTPChecker struct {
	client *http.Client
}

func NewHTTPChecker() *HTTPChecker {
	return &HTTPChecker{
		client: &http.Client{
			CheckRedirect: func(
				req *http.Request,
				via []*http.Request,
			) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func (h *HTTPChecker) Check(
	ctx context.Context,
	check config.HTTPCheck,
) Result {
	result := Result{
		Name:           check.Name,
		URL:            check.URL,
		ExpectedStatus: check.ExpectedStatus,
		Status:         StatusError,
		Timestamp:      time.Now().UTC(),
	}

	ctx, cancel := context.WithTimeout(ctx, check.Timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(
		ctx,
		check.Method,
		check.URL,
		nil,
	)

	if err != nil {
		result.Error = fmt.Sprintf("create request: %v", err)
		return result
	}

	req.Header.Set("User-Agent", "idv")
	req.Header.Set("Accept", "*/*")

	start := time.Now()

	resp, err := h.client.Do(req)

	result.Duration = time.Since(start)

	if err != nil {
		result.Error = fmt.Sprintf("execute request: %v", err)
		return result
	}

	defer resp.Body.Close()

	result.ActualStatus = resp.StatusCode

	if resp.StatusCode != check.ExpectedStatus {
		result.Status = StatusFail
		result.Error = fmt.Sprintf(
			"expected HTTP %d, got HTTP %d",
			check.ExpectedStatus,
			resp.StatusCode,
		)

		return result
	}

	result.Status = StatusPass

	return result
}
