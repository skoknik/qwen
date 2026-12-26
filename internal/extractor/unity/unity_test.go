package unity

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://learn.unity.com/tutorial/shader-graph-basics")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://learn.unity.com/pathways")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseTutorialJSON(t *testing.T) {
	raw := `{"id":"u55","title":"Shader Graph Basics","duration":940,"mp4":"https://cdn.unity.com/u55.mp4"}`
	info, err := ParseTutorialJSON(raw, "shader-graph-basics", "https://learn.unity.com/tutorial/shader-graph-basics")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ID != "u55" || info.Title != "Shader Graph Basics" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseTutorialJSON(`{}`, "x", "https://learn.unity.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
