package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestAnalyzeReaderMetrics(t *testing.T) {
	analysis, err := AnalyzeReader("sample.txt", strings.NewReader("alpha beta beta\nGamma beta\n"))
	if err != nil {
		t.Fatalf("AnalyzeReader: %v", err)
	}
	prompt := analysis.Prompt
	if prompt.Lines != 2 {
		t.Fatalf("lines = %d, want 2", prompt.Lines)
	}
	if prompt.Words != 5 {
		t.Fatalf("words = %d, want 5", prompt.Words)
	}
	if prompt.Chars != 25 {
		t.Fatalf("chars = %d, want 25", prompt.Chars)
	}
	if prompt.LongestLine != 15 {
		t.Fatalf("longest line = %d, want 15", prompt.LongestLine)
	}
	if diff := prompt.Repetition - 0.4; diff > 1e-9 || diff < -1e-9 {
		t.Fatalf("repetition = %f, want 0.4", prompt.Repetition)
	}
}

func TestAnalyzeReaderLongLine(t *testing.T) {
	line := strings.Repeat("x", 100000)
	analysis, err := AnalyzeReader("long.txt", strings.NewReader(line+"\n"))
	if err != nil {
		t.Fatalf("AnalyzeReader: %v", err)
	}
	if analysis.Prompt.Words != 1 {
		t.Fatalf("words = %d, want 1", analysis.Prompt.Words)
	}
	if analysis.Prompt.LongestLine != 100000 {
		t.Fatalf("longest line = %d, want 100000", analysis.Prompt.LongestLine)
	}
}

func TestTopWordsOrder(t *testing.T) {
	analysis, err := AnalyzeReader("words.txt", strings.NewReader("b b a c c c\n"))
	if err != nil {
		t.Fatalf("AnalyzeReader: %v", err)
	}
	top := analysis.TopWords(2)
	if len(top) != 2 {
		t.Fatalf("len = %d, want 2", len(top))
	}
	if top[0].Word != "c" || top[0].Count != 3 {
		t.Fatalf("first = %+v, want c with 3", top[0])
	}
	if top[1].Word != "b" || top[1].Count != 2 {
		t.Fatalf("second = %+v, want b with 2", top[1])
	}
}

func TestAggregateMergesCounts(t *testing.T) {
	first, err := AnalyzeReader("a.txt", strings.NewReader("red blue blue\n"))
	if err != nil {
		t.Fatalf("AnalyzeReader: %v", err)
	}
	second, err := AnalyzeReader("b.txt", strings.NewReader("blue green\n"))
	if err != nil {
		t.Fatalf("AnalyzeReader: %v", err)
	}
	merged := Aggregate([]Analysis{first, second}, 1)
	if len(merged) != 1 {
		t.Fatalf("len = %d, want 1", len(merged))
	}
	if merged[0].Word != "blue" || merged[0].Count != 3 {
		t.Fatalf("merged = %+v, want blue with 3", merged[0])
	}
}

func TestCollectSortsByWords(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "short.txt"), "one two\n")
	writeFile(t, filepath.Join(dir, "long.txt"), "one two three four five\n")

	items, err := Collect(dir)
	if err != nil {
		t.Fatalf("Collect: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("len = %d, want 2", len(items))
	}
	if filepath.Base(items[0].Prompt.Path) != "long.txt" {
		t.Fatalf("first = %s, want long.txt", items[0].Prompt.Path)
	}
}
