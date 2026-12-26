package reporters

import (
	"fmt"
	"io"
	"strconv"
	"text/tabwriter"
	"time"

	"github.com/somarkn99/intelligent-deployment-verification/internal/checks"
)

type Summary struct {
	Total  int
	Passed int
	Failed int
	Errors int
}

func PrintResults(out io.Writer, results []checks.Result) (Summary, error) {
	summary := Summary{
		Total: len(results),
	}

	table := tabwriter.NewWriter(out, 0, 4, 3, ' ', 0)

	fmt.Fprintln(table, "CHECK\tSTATUS\tEXPECTED\tACTUAL\tLATENCY")

	for _, result := range results {
		switch result.Status {
		case checks.StatusPass:
			summary.Passed++
		case checks.StatusFail:
			summary.Failed++
		default:
			summary.Errors++
		}

		actual := "-"

		if result.ActualStatus != 0 {
			actual = strconv.Itoa(result.ActualStatus)
		}

		latency := result.Duration.Round(time.Microsecond)

		fmt.Fprintf(
			table,
			"%s\t%s\t%d\t%s\t%s\n",
			result.Name,
			result.Status,
			result.ExpectedStatus,
			actual,
			latency,
		)
	}

	if err := table.Flush(); err != nil {
		return summary, err
	}

	fmt.Fprintln(out)

	for _, result := range results {
		if result.Error != "" {
			fmt.Fprintf(out, "[%s] %s: %s\n",
				result.Status,
				result.Name,
				result.Error,
			)
		}
	}

	_, err := fmt.Fprintf(
		out,
		"\nTotal: %d | Passed: %d | Failed: %d | Errors: %d\n",
		summary.Total,
		summary.Passed,
		summary.Failed,
		summary.Errors,
	)

	return summary, err
}
