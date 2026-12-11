package main

import (
	"flag"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/anyak4rzh/trace-summarizer/internal/summary"
	"github.com/anyak4rzh/trace-summarizer/internal/trace"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "trsum:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("trsum", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	group := fs.String("group", "route", "group key: route, status or none")
	fs.Usage = func() {
		fmt.Fprintln(fs.Output(), "usage: trsum traces.jsonl --group route")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("expected one traces file, got %d", fs.NArg())
	}
	f, err := os.Open(fs.Arg(0))
	if err != nil {
		return err
	}
	defer f.Close()
	spans, err := trace.Parse(f)
	if err != nil {
		return err
	}
	groups, err := summary.Summarize(spans, *group)
	if err != nil {
		return err
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "GROUP\tCOUNT\tP50\tP90\tP99\tMAX")
	for _, g := range groups {
		fmt.Fprintf(w, "%s\t%d\t%.1f\t%.1f\t%.1f\t%.1f\n", g.Key, g.Count, g.P50, g.P90, g.P99, g.Max)
	}
	return w.Flush()
}
