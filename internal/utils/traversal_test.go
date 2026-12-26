package utils

import (
	"encoding/json"
	"testing"
)

func TestTraverse(t *testing.T) {
	var root any
	if err := json.Unmarshal([]byte(`{"a":{"items":[{"id":"v1","dur":"120"},{"id":"v2","dur":45}]}}`), &root); err != nil {
		t.Fatal(err)
	}
	if got := TraverseString(root, "a", "items", 0, "id"); got != "v1" {
		t.Fatalf("got %q, want v1", got)
	}
	if got := TraverseString(root, "a", "items", -1, "id"); got != "v2" {
		t.Fatalf("negative index got %q, want v2", got)
	}
	if got := TraverseFloat(root, "a", "items", 0, "dur"); got != 120 {
		t.Fatalf("got %v, want 120", got)
	}
	if got := Traverse(root, "missing", 0); got != nil {
		t.Fatalf("expected nil, got %v", got)
	}
}
