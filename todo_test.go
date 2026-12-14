package main

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestAddAssignsNextID(t *testing.T) {
	tasks := Add(nil, "first")
	tasks = Add(tasks, "second")
	want := []Task{{ID: 1, Title: "first"}, {ID: 2, Title: "second"}}
	if !reflect.DeepEqual(tasks, want) {
		t.Fatalf("got %+v, want %+v", tasks, want)
	}
}

func TestMarkDone(t *testing.T) {
	tasks := []Task{{ID: 1, Title: "a"}, {ID: 2, Title: "b"}}
	out, err := MarkDone(tasks, 2)
	if err != nil {
		t.Fatal(err)
	}
	if !out[1].Done || out[0].Done {
		t.Fatalf("got %+v", out)
	}
	if tasks[1].Done {
		t.Fatal("input slice was mutated")
	}
	again, err := MarkDone(out, 2)
	if err != nil || !again[1].Done {
		t.Fatalf("marking done twice should succeed, got %+v, %v", again, err)
	}
}

func TestMarkDoneUnknownID(t *testing.T) {
	_, err := MarkDone([]Task{{ID: 1, Title: "a"}}, 99)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("got %v, want ErrNotFound", err)
	}
}

func TestDelete(t *testing.T) {
	tasks := []Task{{ID: 1, Title: "a"}, {ID: 2, Title: "b"}, {ID: 3, Title: "c"}}
	out, err := Delete(tasks, 2)
	if err != nil {
		t.Fatal(err)
	}
	want := []Task{{ID: 1, Title: "a"}, {ID: 3, Title: "c"}}
	if !reflect.DeepEqual(out, want) {
		t.Fatalf("got %+v, want %+v", out, want)
	}
	if len(tasks) != 3 {
		t.Fatal("input slice was mutated")
	}
}

func TestDeleteUnknownID(t *testing.T) {
	_, err := Delete(nil, 1)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("got %v, want ErrNotFound", err)
	}
}

func TestIDsAfterDeleteOfMiddleItem(t *testing.T) {
	tasks := Add(nil, "a")
	tasks = Add(tasks, "b")
	tasks = Add(tasks, "c")
	tasks, err := Delete(tasks, 2)
	if err != nil {
		t.Fatal(err)
	}
	tasks = Add(tasks, "d")
	if got := tasks[len(tasks)-1].ID; got != 4 {
		t.Fatalf("new id = %d, want 4", got)
	}
}

func TestStoreLoadMissingFile(t *testing.T) {
	s := Store{Path: filepath.Join(t.TempDir(), "missing.json")}
	tasks, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 0 {
		t.Fatalf("got %+v, want empty", tasks)
	}
}

func TestStoreLoadEmptyFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "empty.json")
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	tasks, err := Store{Path: path}.Load()
	if err != nil || len(tasks) != 0 {
		t.Fatalf("got %+v, %v; want empty list and no error", tasks, err)
	}
}

func TestStoreSaveLoadRoundTrip(t *testing.T) {
	s := Store{Path: filepath.Join(t.TempDir(), "tasks.json")}
	want := Add(nil, "buy milk")
	want, _ = MarkDone(want, 1)
	if err := s.Save(want); err != nil {
		t.Fatal(err)
	}
	got, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestStoreCorruptFileErrorsAndIsNotOverwritten(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	corrupt := []byte(`[{"id": 1, "title": `)
	if err := os.WriteFile(path, corrupt, 0o644); err != nil {
		t.Fatal(err)
	}
	s := Store{Path: path}
	if _, err := s.Load(); err == nil {
		t.Fatal("expected error for corrupt file")
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(corrupt) {
		t.Fatalf("corrupt file was modified: %q", after)
	}
}

func TestStoreSaveLeavesNoTempFiles(t *testing.T) {
	dir := t.TempDir()
	s := Store{Path: filepath.Join(dir, "tasks.json")}
	if err := s.Save(Add(nil, "x")); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "tasks.json" {
		t.Fatalf("unexpected files in dir: %v", entries)
	}
}
