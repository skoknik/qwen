package teletask

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.tele-task.de/lecture/video/5821/")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.tele-task.de/series/")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseLectureJSON(t *testing.T) {
	raw := `{"title":"Distributed Systems","speaker":"Prof. Meinel","duration":5100,"desktop_mp4":"https://cdn.tele-task.de/5821_d.mp4","speaker_mp4":"https://cdn.tele-task.de/5821_s.mp4"}`
	info, err := ParseLectureJSON(raw, "5821", "https://www.tele-task.de/lecture/video/5821/")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Uploader != "Prof. Meinel" || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseLectureJSON(`{}`, "x", "https://www.tele-task.de"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
