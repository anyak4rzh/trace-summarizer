package trace

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// Span is one request trace line: a route, a duration in milliseconds and a
// status code.
type Span struct {
	Route      string  `json:"route"`
	DurationMS float64 `json:"duration_ms"`
	Status     int     `json:"status"`
}

// Parse reads newline-delimited JSON spans. Blank lines and lines starting
// with a hash are skipped so annotated captures can be fed in directly.
func Parse(r io.Reader) ([]Span, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	var spans []Span
	line := 0
	for sc.Scan() {
		line++
		text := strings.TrimSpace(sc.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		var s Span
		if err := json.Unmarshal([]byte(text), &s); err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		if s.Route == "" {
			return nil, fmt.Errorf("line %d: missing route", line)
		}
		if s.DurationMS < 0 {
			return nil, fmt.Errorf("line %d: negative duration", line)
		}
		spans = append(spans, s)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return spans, nil
}
