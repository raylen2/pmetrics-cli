package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSplitArgsMovesFlagsFirst(t *testing.T) {
	flags, positional := splitArgs([]string{"prompts", "--top", "5", "--json"})
	if len(positional) != 1 || positional[0] != "prompts" {
		t.Fatalf("positional = %v", positional)
	}
	if strings.Join(flags, " ") != "--top 5 --json" {
		t.Fatalf("flags = %v", flags)
	}
}

func TestRunRanksDirectory(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"repeat.prompt": "be short be short be short\n",
		"varied.prompt": "explain the migration plan and name the owners\n",
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	var out, errb bytes.Buffer
	if code := run([]string{dir, "--top", "1"}, &out, &errb); code != 0 {
		t.Fatalf("exit code = %d, stderr = %s", code, errb.String())
	}
	if !strings.Contains(out.String(), "repeat.prompt") {
		t.Fatalf("output missing top prompt: %s", out.String())
	}
	if strings.Contains(out.String(), "varied.prompt") {
		t.Fatalf("output ignored --top: %s", out.String())
	}
}
