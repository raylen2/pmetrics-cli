# pmetrics-cli

`pmetrics` walks a directory of prompt files and ranks them by length and repetition, so you can spot the ones that keep repeating the same instructions.

## Quick start

```sh
git clone https://github.com/raylen2/pmetrics-cli
cd pmetrics-cli
go run . prompts/ --top 3
```

```text
PROMPT                                   WORDS   UNIQ   REPEAT
prompts/support/refund.prompt               41     18    46.2%
prompts/support/shipping.prompt             37     24    31.4%
prompts/onboarding/welcome.md               52     39    12.0%
```

`--top` limits how many rows come back; the default is 10. The directory argument can appear before or after the flags.

## How it works

1. `collect` walks the directory and keeps `.txt`, `.md`, and `.prompt` files, skipping hidden folders.
2. `readPrompt` streams each file through a `bufio.Scanner` with a 1 MiB line cap, so very long single-line prompts do not break the run.
3. `tokenize` lowercases the text and splits on anything that is not a letter or digit.
4. `Analyze` counts words, unique words, and bigrams; repetition is `1 - unique bigrams / total bigrams`.

A prompt with no repeated two-word sequences scores 0%. A prompt that says "be concise" ten times scores close to 100%.

## Options

| Flag | Default | Description |
| --- | --- | --- |
| `--top N` | `10` | number of prompt files to report |
| `--json` | `false` | print the ranked results as JSON |
| `-h` | | print usage and exit |

Exit codes: `0` success, `1` read or walk error, `2` bad flags or missing directory.

## JSON output

```sh
go run . prompts/ --top 2 --json
```

```json
[
  {
    "path": "prompts/support/refund.prompt",
    "lines": 6,
    "chars": 244,
    "words": 41,
    "unique_words": 18,
    "repetition": 0.4615
  }
]
```

## Project layout

- `main.go` handles flags, the directory walk, and table or JSON output
- `metrics.go` holds the tokenizer and `Analyze`
- `metrics_test.go` covers tokenizing, metrics, and ranking

## Development and tests

```sh
go test ./...
gofmt -l .
go vet ./...
```

Tests use `t.TempDir()` and write small prompt files, so nothing outside the temp folder is touched.

## Limitations

Repetition is a bigram ratio, not a semantic judgement. Prompts written in a language without spaces between words will report low word counts, and the scanner stops at 1 MiB per line.
