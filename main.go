package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"text/tabwriter"
)

const usageText = `pmetrics reports length and repetition metrics for prompt collections.

Usage:
  pmetrics [flags] <directory>

Flags:
  --top int         number of files to report (default 10)
  --min-words int   skip files with fewer words (default 1)
  --words int       repeated words to list (default 5)
  --json            emit JSON instead of a table
`

type jsonReport struct {
	Directory      string      `json:"directory"`
	Files          int         `json:"files"`
	TotalWords     int         `json:"total_words"`
	MeanRepetition float64     `json:"mean_repetition"`
	Prompts        []Prompt    `json:"prompts"`
	TopWords       []WordCount `json:"top_words"`
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("pmetrics", flag.ContinueOnError)
	flags.SetOutput(stderr)
	top := flags.Int("top", 10, "number of files to report")
	minWords := flags.Int("min-words", 1, "skip files with fewer words")
	wordLimit := flags.Int("words", 5, "repeated words to list")
	asJSON := flags.Bool("json", false, "emit JSON instead of a table")
	flags.Usage = func() { fmt.Fprint(stderr, usageText) }

	if err := flags.Parse(args); err != nil {
		return 2
	}
	if flags.NArg() != 1 {
		flags.Usage()
		return 2
	}
	if *top <= 0 {
		fmt.Fprintln(stderr, "pmetrics: --top must be positive")
		return 2
	}
	if *minWords < 0 {
		fmt.Fprintln(stderr, "pmetrics: --min-words cannot be negative")
		return 2
	}
	if *wordLimit < 0 {
		fmt.Fprintln(stderr, "pmetrics: --words cannot be negative")
		return 2
	}

	dir := flags.Arg(0)
	items, err := Collect(dir)
	if err != nil {
		fmt.Fprintf(stderr, "pmetrics: %v\n", err)
		return 1
	}

	kept := make([]Analysis, 0, len(items))
	for _, item := range items {
		if item.Prompt.Words >= *minWords {
			kept = append(kept, item)
		}
	}
	if len(kept) == 0 {
		fmt.Fprintf(stderr, "pmetrics: no prompt files with at least %d words under %s\n", *minWords, dir)
		return 1
	}
	if len(kept) > *top {
		kept = kept[:*top]
	}

	aggregate := Aggregate(kept, *wordLimit)
	totalWords := 0
	repetition := 0.0
	for _, item := range kept {
		totalWords += item.Prompt.Words
		repetition += item.Prompt.Repetition
	}
	mean := repetition / float64(len(kept))

	if *asJSON {
		report := jsonReport{
			Directory:      dir,
			Files:          len(kept),
			TotalWords:     totalWords,
			MeanRepetition: mean,
			Prompts:        make([]Prompt, 0, len(kept)),
			TopWords:       aggregate,
		}
		for _, item := range kept {
			report.Prompts = append(report.Prompts, item.Prompt)
		}
		encoder := json.NewEncoder(stdout)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(report); err != nil {
			fmt.Fprintf(stderr, "pmetrics: %v\n", err)
			return 1
		}
		return 0
	}

	table := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(table, "PROMPT\tLINES\tWORDS\tCHARS\tREPEAT")
	for _, item := range kept {
		prompt := item.Prompt
		fmt.Fprintf(table, "%s\t%d\t%d\t%d\t%.3f\n", prompt.Path, prompt.Lines, prompt.Words, prompt.Chars, prompt.Repetition)
	}
	table.Flush()

	fmt.Fprintf(stdout, "\nfiles=%d words=%d mean_repetition=%.3f\n", len(kept), totalWords, mean)
	if len(aggregate) > 0 {
		fmt.Fprint(stdout, "repeated words:")
		for _, word := range aggregate {
			fmt.Fprintf(stdout, " %s(%d)", word.Word, word.Count)
		}
		fmt.Fprintln(stdout)
	}
	return 0
}
