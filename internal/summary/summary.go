package summary

import (
	"fmt"
	"math"
	"sort"
	"strconv"

	"github.com/anyak4rzh/trace-summarizer/internal/trace"
)

// Group holds latency percentiles for one bucket of spans.
type Group struct {
	Key   string
	Count int
	P50   float64
	P90   float64
	P99   float64
	Max   float64
}

// Summarize buckets spans by key and computes nearest-rank percentiles per
// bucket. Results are sorted by bucket key so output is stable.
func Summarize(spans []trace.Span, key string) ([]Group, error) {
	buckets := make(map[string][]float64)
	for _, s := range spans {
		k, err := keyOf(s, key)
		if err != nil {
			return nil, err
		}
		buckets[k] = append(buckets[k], s.DurationMS)
	}
	groups := make([]Group, 0, len(buckets))
	for k, d := range buckets {
		sort.Float64s(d)
		groups = append(groups, Group{
			Key:   k,
			Count: len(d),
			P50:   percentile(d, 50),
			P90:   percentile(d, 90),
			P99:   percentile(d, 99),
			Max:   d[len(d)-1],
		})
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i].Key < groups[j].Key })
	return groups, nil
}

func keyOf(s trace.Span, key string) (string, error) {
	switch key {
	case "route":
		return s.Route, nil
	case "status":
		return strconv.Itoa(s.Status), nil
	case "none":
		return "all", nil
	default:
		return "", fmt.Errorf("unknown group key %q", key)
	}
}

func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	rank := int(math.Ceil(p / 100 * float64(len(sorted))))
	if rank < 1 {
		rank = 1
	}
	if rank > len(sorted) {
		rank = len(sorted)
	}
	return sorted[rank-1]
}
