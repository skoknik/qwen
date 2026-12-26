package jslib

import "testing"

func TestParseDevalue(t *testing.T) {
	raw := []byte(`[{"title":1,"tags":2},"Demo Video",[3,4],"go","yt-dlp"]`)
	val, err := ParseDevalue(raw)
	if err != nil {
		t.Fatalf("ParseDevalue: %v", err)
	}
	m, ok := val.(map[string]any)
	if !ok {
		t.Fatalf("ожидалась map, получено %T", val)
	}
	if m["title"] != "Demo Video" {
		t.Fatalf("title = %v", m["title"])
	}
	tags, _ := m["tags"].([]any)
	if len(tags) != 2 || tags[0] != "go" || tags[1] != "yt-dlp" {
		t.Fatalf("tags = %v", tags)
	}
}
