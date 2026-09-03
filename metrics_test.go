package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTokenizeSplitsOnPunctuation(t *testing.T) {
	got := tokenize("Be concise, be kind!")
	want := []string{"be", "concise", "be", "kind"}
	if len(got) != len(want) {
		t.Fatalf("token count = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("token %d = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestAnalyzeCountsWordsAndUniques(t *testing.T) {
	st := Analyze("write a test\nwrite a test\n")
	if st.Words != 6 {
		t.Fatalf("words = %d, want 6", st.Words)
	}
	if st.UniqueWords != 3 {
		t.Fatalf("unique words = %d, want 3", st.UniqueWords)
	}
	if st.Repetition <= 0 {
		t.Fatalf("repetition = %f, want positive", st.Repetition)
	}
}

func TestAnalyzeEmptyText(t *testing.T) {
	st := Analyze("")
	if st.Words != 0 || st.Chars != 0 || st.Repetition != 0 {
		t.Fatalf("unexpected stats for empty text: %+v", st)
	}
}

func TestTypeTokenRatio(t *testing.T) {
	st := Analyze("alpha beta gamma")
	if ratio := TypeTokenRatio(st); ratio != 1 {
		t.Fatalf("ratio = %f, want 1", ratio)
	}
	if ratio := TypeTokenRatio(Stats{}); ratio != 0 {
		t.Fatalf("ratio for empty stats = %f, want 0", ratio)
	}
}

func TestReadPromptCountsLines(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "one.prompt")
	if err := os.WriteFile(path, []byte("first\nsecond\nthird\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	text, lines, err := readPrompt(path)
	if err != nil {
		t.Fatal(err)
	}
	if lines != 3 {
		t.Fatalf("lines = %d, want 3", lines)
	}
	if text != "first\nsecond\nthird\n" {
		t.Fatalf("text = %q", text)
	}
}

func TestRankOrdersByRepetition(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"repeat.prompt": "keep it short keep it short keep it short\n",
		"varied.prompt": "summarise the changelog and list open questions\n",
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	paths, err := collect(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 2 {
		t.Fatalf("collected %d paths, want 2", len(paths))
	}
	results, err := rank(paths)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(results[0].Path) != "repeat.prompt" {
		t.Fatalf("top result = %s, want repeat.prompt", results[0].Path)
	}
}
