package summary

import (
	"testing"

	"github.com/anyak4rzh/trace-summarizer/internal/trace"
)

func TestSummarizePercentiles(t *testing.T) {
	spans := []trace.Span{
		{Route: "/a", DurationMS: 10, Status: 200},
		{Route: "/a", DurationMS: 20, Status: 200},
		{Route: "/a", DurationMS: 30, Status: 500},
		{Route: "/a", DurationMS: 40, Status: 200},
		{Route: "/b", DurationMS: 5, Status: 200},
	}
	groups, err := Summarize(spans, "route")
	if err != nil {
		t.Fatalf("summarize: %v", err)
	}
	if len(groups) != 2 {
		t.Fatalf("got %d groups, want 2", len(groups))
	}
	a := groups[0]
	if a.Key != "/a" || a.Count != 4 {
		t.Fatalf("unexpected bucket: %+v", a)
	}
	if a.P50 != 20 || a.P90 != 40 || a.P99 != 40 || a.Max != 40 {
		t.Fatalf("unexpected percentiles: %+v", a)
	}
	if groups[1].Key != "/b" || groups[1].P50 != 5 {
		t.Fatalf("unexpected second bucket: %+v", groups[1])
	}
}

func TestSummarizeByStatus(t *testing.T) {
	spans := []trace.Span{
		{Route: "/a", DurationMS: 10, Status: 200},
		{Route: "/b", DurationMS: 30, Status: 500},
		{Route: "/c", DurationMS: 20, Status: 200},
	}
	groups, err := Summarize(spans, "status")
	if err != nil {
		t.Fatalf("summarize: %v", err)
	}
	if len(groups) != 2 {
		t.Fatalf("got %d groups, want 2", len(groups))
	}
	if groups[0].Key != "200" || groups[0].Count != 2 || groups[0].Max != 20 {
		t.Fatalf("unexpected status bucket: %+v", groups[0])
	}
}

func TestSummarizeNoneKey(t *testing.T) {
	spans := []trace.Span{
		{Route: "/a", DurationMS: 10},
		{Route: "/b", DurationMS: 90},
	}
	groups, err := Summarize(spans, "none")
	if err != nil {
		t.Fatalf("summarize: %v", err)
	}
	if len(groups) != 1 || groups[0].Key != "all" || groups[0].Max != 90 {
		t.Fatalf("unexpected aggregate: %+v", groups)
	}
}

func TestSummarizeRejectsUnknownKey(t *testing.T) {
	spans := []trace.Span{{Route: "/a", DurationMS: 10}}
	if _, err := Summarize(spans, "path"); err == nil {
		t.Fatal("expected error for unknown group key")
	}
}
