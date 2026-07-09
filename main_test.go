package main

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"testing"
)

func TestRunJSONReport(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "prompt.txt"), "alpha beta beta gamma\n")

	var stdout, stderr bytes.Buffer
	code := run([]string{"--json", dir}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit = %d, stderr = %s", code, stderr.String())
	}

	var report jsonReport
	if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
		t.Fatalf("decode report: %v", err)
	}
	if report.Files != 1 {
		t.Fatalf("files = %d, want 1", report.Files)
	}
	if report.TotalWords != 4 {
		t.Fatalf("total words = %d, want 4", report.TotalWords)
	}
	if len(report.Prompts) != 1 {
		t.Fatalf("prompts = %d, want 1", len(report.Prompts))
	}
	if len(report.TopWords) == 0 || report.TopWords[0].Word != "beta" {
		t.Fatalf("top words = %+v, want beta first", report.TopWords)
	}
}

func TestRunRejectsZeroTop(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--top", "0", t.TempDir()}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("exit = %d, want 2", code)
	}
}

func TestRunEmptyDirectory(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{t.TempDir()}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
}
