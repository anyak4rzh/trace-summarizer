package trace

import (
	"strings"
	"testing"
)

func TestParseReadsSpans(t *testing.T) {
	input := `{"route":"/a","duration_ms":12.5,"status":200}
# annotated capture
{"route":"/b","duration_ms":4,"status":500}
`
	spans, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(spans) != 2 {
		t.Fatalf("got %d spans, want 2", len(spans))
	}
	if spans[0].Route != "/a" || spans[0].DurationMS != 12.5 {
		t.Fatalf("unexpected first span: %+v", spans[0])
	}
	if spans[1].Status != 500 {
		t.Fatalf("unexpected second span: %+v", spans[1])
	}
}

func TestParseRejectsMissingRoute(t *testing.T) {
	_, err := Parse(strings.NewReader("{\"duration_ms\":3}\n"))
	if err == nil {
		t.Fatal("expected error for missing route")
	}
}

func TestParseRejectsNegativeDuration(t *testing.T) {
	_, err := Parse(strings.NewReader("{\"route\":\"/a\",\"duration_ms\":-1}\n"))
	if err == nil {
		t.Fatal("expected error for negative duration")
	}
}

func TestParseReportsLineNumber(t *testing.T) {
	input := "{\"route\":\"/a\",\"duration_ms\":1}\nnot json\n"
	_, err := Parse(strings.NewReader(input))
	if err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Fatalf("expected line 2 error, got %v", err)
	}
}
