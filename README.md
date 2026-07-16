# prompt-metrics

Prompt collections grow by copy and paste, and length or repetition drift goes unnoticed until output quality drops. This tool walks a directory of prompt files and prints one row per file.

## Behavior

- Recurses through the directory and treats every regular file as a prompt.
- Reports lines, words, characters, longest line, and a repetition score.
- Repetition is `1 - distinct tokens / total tokens` after lower-casing and trimming punctuation.
- Rows are sorted by word count, highest first.
- `--top` caps the number of rows, `--min-words` drops short files.
- `--words` controls how many repeated words are listed in the summary.
- `--json` emits the same data for scripts.

## Usage

```
go install github.com/hrashers-war/prompt-metrics@latest
pmetrics prompts/ --top 10
```

```
PROMPT              LINES  WORDS  CHARS  REPEAT
prompts/system.md      12    240   1580   0.412
prompts/review.txt      8    180   1210   0.377

files=2 words=420 mean_repetition=0.395
repeated words: the(28) you(19) and(14) to(11) a(9)
```

## Caveats

- Tokenization is whitespace splitting plus punctuation trimming, not a model tokenizer.
- A single line is capped at 4 MiB by the scanner buffer.
- Metrics are per file; near-duplicate prompts in different files are counted separately.

## Tests

```
go test ./...
```
