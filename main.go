// Command pmetrics reports length and repetition metrics for a collection of
// prompt files. It walks a directory, reads each prompt with a buffered line
// scanner, and ranks the files by how repetitive their wording is.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// promptExts lists the file extensions treated as prompt documents.
var promptExts = map[string]bool{".txt": true, ".md": true, ".prompt": true}

// fileResult pairs a prompt file with the metrics computed for it.
type fileResult struct {
	Path       string  `json:"path"`
	Lines      int     `json:"lines"`
	Chars      int     `json:"chars"`
	Words      int     `json:"words"`
	Unique     int     `json:"unique_words"`
	Repetition float64 `json:"repetition"`
}

// collect walks root and returns every prompt file it finds, sorted by path.
func collect(root string) ([]string, error) {
	var paths []string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if strings.HasPrefix(d.Name(), ".") && path != root {
				return filepath.SkipDir
			}
			return nil
		}
		if promptExts[strings.ToLower(filepath.Ext(path))] {
			paths = append(paths, path)
		}
		return nil
	})
	sort.Strings(paths)
	return paths, err
}

// readPrompt scans a single file line by line and returns its text plus the
// number of lines that were read.
func readPrompt(path string) (string, int, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	var b strings.Builder
	lines := 0
	for scanner.Scan() {
		lines++
		b.WriteString(scanner.Text())
		b.WriteByte('\n')
	}
	if err := scanner.Err(); err != nil {
		return "", 0, err
	}
	return b.String(), lines, nil
}

// rank analyses every path and returns results ordered by repetition, then by
// word count, highest first.
func rank(paths []string) ([]fileResult, error) {
	results := make([]fileResult, 0, len(paths))
	for _, p := range paths {
		text, lines, err := readPrompt(p)
		if err != nil {
			return nil, err
		}
		st := Analyze(text)
		results = append(results, fileResult{
			Path:       p,
			Lines:      lines,
			Chars:      st.Chars,
			Words:      st.Words,
			Unique:     st.UniqueWords,
			Repetition: st.Repetition,
		})
	}
	sort.SliceStable(results, func(i, j int) bool {
		if results[i].Repetition != results[j].Repetition {
			return results[i].Repetition > results[j].Repetition
		}
		return results[i].Words > results[j].Words
	})
	return results, nil
}

func writeTable(w io.Writer, results []fileResult) {
	fmt.Fprintf(w, "%-40s %6s %6s %8s\n", "PROMPT", "WORDS", "UNIQ", "REPEAT")
	for _, r := range results {
		fmt.Fprintf(w, "%-40s %6d %6d %7.1f%%\n", trim(r.Path, 40), r.Words, r.Unique, r.Repetition*100)
	}
}

func trim(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return "..." + s[len(s)-n+3:]
}

// splitArgs separates flags from positional arguments so the directory may
// appear before or after the flags on the command line.
func splitArgs(args []string) (flags, positional []string) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "-") {
			flags = append(flags, a)
			if !strings.Contains(a, "=") && (a == "--top" || a == "-top") && i+1 < len(args) {
				i++
				flags = append(flags, args[i])
			}
			continue
		}
		positional = append(positional, a)
	}
	return flags, positional
}

func run(args []string, stdout, stderr io.Writer) int {
	flags, positional := splitArgs(args)
	fs := flag.NewFlagSet("pmetrics", flag.ContinueOnError)
	fs.SetOutput(stderr)
	top := fs.Int("top", 10, "number of prompts to report")
	asJSON := fs.Bool("json", false, "emit results as JSON")
	if err := fs.Parse(append(flags, positional...)); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "usage: pmetrics [--top N] [--json] <prompts-dir>")
		return 2
	}
	if *top < 1 {
		fmt.Fprintln(stderr, "pmetrics: --top must be at least 1")
		return 2
	}

	paths, err := collect(fs.Arg(0))
	if err != nil {
		fmt.Fprintf(stderr, "pmetrics: %v\n", err)
		return 1
	}
	results, err := rank(paths)
	if err != nil {
		fmt.Fprintf(stderr, "pmetrics: %v\n", err)
		return 1
	}
	if len(results) > *top {
		results = results[:*top]
	}

	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(results); err != nil {
			fmt.Fprintf(stderr, "pmetrics: %v\n", err)
			return 1
		}
		return 0
	}
	writeTable(stdout, results)
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
