package file

import (
	"path/filepath"
	"testing"
)

func TestWriteFileCreateAndAppend(t *testing.T) {
	p := filepath.Join(t.TempDir(), "test.txt")

	if err := WriteFile(p, []byte("hello ")); err != nil {
		t.Fatalf("first WriteFile failed: %v", err)
	}
	if err := WriteFile(p, []byte("world")); err != nil {
		t.Fatalf("append WriteFile failed: %v", err)
	}

	got, err := ReadFile(p)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if string(got) != "hello world" {
		t.Fatalf("expected %q, got %q", "hello world", string(got))
	}
}

func TestIsFileAndCheckFileExist(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "missing.txt")

	if CheckFileExist(missing) {
		t.Fatal("missing file should not exist")
	}
	if IsFile(missing) {
		t.Fatal("missing path should not be considered a file")
	}
	if IsDir(missing) {
		t.Fatal("missing path should not be considered a dir")
	}
	if !IsDir(dir) || IsFile(dir) {
		t.Fatal("temp dir should be dir and not file")
	}

	f := filepath.Join(dir, "a.txt")
	if err := WriteFile(f, []byte("x")); err != nil {
		t.Fatal(err)
	}
	if !CheckFileExist(f) || !IsFile(f) || IsDir(f) {
		t.Fatal("created file should exist and be a file")
	}
}

func TestCSVCreateAndReadStripsBOM(t *testing.T) {
	p := filepath.Join(t.TempDir(), "data.csv")
	want := [][]string{
		{"name", "value"},
		{"alice", "100"},
	}
	if err := CreateCsv(want, p); err != nil {
		t.Fatalf("CreateCsv failed: %v", err)
	}
	got, err := ReadCsv(p)
	if err != nil {
		t.Fatalf("ReadCsv failed: %v", err)
	}
	if len(got) != 2 || got[0][0] != "name" || got[1][1] != "100" {
		t.Fatalf("unexpected CSV rows (BOM may not be stripped): %#v", got)
	}
}
