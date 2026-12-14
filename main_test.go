package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func runCmd(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := run(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestRunExitCodes(t *testing.T) {
	t.Setenv("TODO_FILE", filepath.Join(t.TempDir(), "tasks.json"))

	tests := []struct {
		name string
		args []string
		want int
	}{
		{"no args", nil, 2},
		{"unknown command", []string{"frobnicate"}, 2},
		{"add without title", []string{"add"}, 2},
		{"add blank title", []string{"add", "  "}, 2},
		{"done without id", []string{"done"}, 2},
		{"done non-numeric id", []string{"done", "abc"}, 2},
		{"delete without id", []string{"delete"}, 2},
		{"done unknown id", []string{"done", "99"}, 1},
		{"delete unknown id", []string{"delete", "99"}, 1},
		{"add", []string{"add", "buy", "milk"}, 0},
		{"list", []string{"list"}, 0},
		{"done existing", []string{"done", "1"}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, _, _ := runCmd(t, tt.args...); got != tt.want {
				t.Fatalf("exit = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestRunCorruptFileReturnsErrorAndKeepsFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	t.Setenv("TODO_FILE", path)
	corrupt := []byte("not json")
	if err := os.WriteFile(path, corrupt, 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, errOut := runCmd(t, "add", "x")
	if code != 1 || errOut == "" {
		t.Fatalf("exit = %d, stderr = %q; want exit 1 with message", code, errOut)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != string(corrupt) {
		t.Fatalf("corrupt file was modified: %q", got)
	}
}
