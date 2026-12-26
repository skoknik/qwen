package utils

import (
	"path/filepath"
	"testing"
)

func TestArchivePersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "archive.txt")
	a, err := OpenArchive(path)
	if err != nil {
		t.Fatal(err)
	}
	if a.Has("youtube", "dQw4w9WgXcQ") {
		t.Fatal("пустой архив не должен содержать запись")
	}
	if err := a.Record("youtube", "dQw4w9WgXcQ"); err != nil {
		t.Fatal(err)
	}
	if !a.Has("youtube", "dQw4w9WgXcQ") {
		t.Fatal("запись должна присутствовать в памяти")
	}

	reopened, err := OpenArchive(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reopened.Has("youtube", "dQw4w9WgXcQ") {
		t.Fatal("запись должна сохраняться между запусками")
	}
}
