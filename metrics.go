package main

import (
	"bufio"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Prompt holds the length statistics for one file.
type Prompt struct {
	Path        string  `json:"path"`
	Lines       int     `json:"lines"`
	Words       int     `json:"words"`
	Chars       int     `json:"chars"`
	LongestLine int     `json:"longest_line"`
	Repetition  float64 `json:"repetition"`
}

// Analysis pairs a prompt with its token counts so callers can rank words
// without reading the file a second time.
type Analysis struct {
	Prompt Prompt
	Counts map[string]int
}

// WordCount is a token and how often it appeared.
type WordCount struct {
	Word  string `json:"word"`
	Count int    `json:"count"`
}

func normalizeToken(raw string) string {
	return strings.Trim(raw, ".,;:!?'()[]{}<>")
}

// AnalyzeReader scans reader line by line and accumulates metrics for path.
func AnalyzeReader(path string, reader io.Reader) (Analysis, error) {
	prompt := Prompt{Path: path}
	counts := make(map[string]int)
	total := 0

	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		prompt.Lines++
		prompt.Chars += len(line)
		if len(line) > prompt.LongestLine {
			prompt.LongestLine = len(line)
		}
		for _, field := range strings.Fields(strings.ToLower(line)) {
			token := normalizeToken(field)
			if token == "" {
				continue
			}
			counts[token]++
			total++
		}
	}
	if err := scanner.Err(); err != nil {
		return Analysis{}, fmt.Errorf("read %s: %w", path, err)
	}

	prompt.Words = total
	if total > 0 {
		prompt.Repetition = 1 - float64(len(counts))/float64(total)
	}
	return Analysis{Prompt: prompt, Counts: counts}, nil
}

// AnalyzeFile opens path and analyzes its contents.
func AnalyzeFile(path string) (Analysis, error) {
	file, err := os.Open(path)
	if err != nil {
		return Analysis{}, err
	}
	defer file.Close()
	return AnalyzeReader(path, file)
}

// Collect walks dir recursively and returns analyses sorted by word count.
func Collect(dir string) ([]Analysis, error) {
	items := make([]Analysis, 0, 16)
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || !entry.Type().IsRegular() {
			return nil
		}
		analysis, err := AnalyzeFile(path)
		if err != nil {
			return err
		}
		items = append(items, analysis)
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Prompt.Words != items[j].Prompt.Words {
			return items[i].Prompt.Words > items[j].Prompt.Words
		}
		return items[i].Prompt.Path < items[j].Prompt.Path
	})
	return items, nil
}

// TopWords returns the most frequent tokens, breaking ties alphabetically.
func (a Analysis) TopWords(limit int) []WordCount {
	words := make([]WordCount, 0, len(a.Counts))
	for word, count := range a.Counts {
		words = append(words, WordCount{Word: word, Count: count})
	}
	sort.Slice(words, func(i, j int) bool {
		if words[i].Count != words[j].Count {
			return words[i].Count > words[j].Count
		}
		return words[i].Word < words[j].Word
	})
	if limit > 0 && len(words) > limit {
		words = words[:limit]
	}
	return words
}

// Aggregate merges token counts across several analyses.
func Aggregate(items []Analysis, limit int) []WordCount {
	merged := make(map[string]int)
	for _, item := range items {
		for word, count := range item.Counts {
			merged[word] += count
		}
	}
	words := make([]WordCount, 0, len(merged))
	for word, count := range merged {
		words = append(words, WordCount{Word: word, Count: count})
	}
	sort.Slice(words, func(i, j int) bool {
		if words[i].Count != words[j].Count {
			return words[i].Count > words[j].Count
		}
		return words[i].Word < words[j].Word
	})
	if limit > 0 && len(words) > limit {
		words = words[:limit]
	}
	return words
}
