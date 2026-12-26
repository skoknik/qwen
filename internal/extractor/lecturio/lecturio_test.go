package lecturio

import (
	"net/url"
	"testing"
)

func TestLecturioAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://app.lecturio.com/lecture/cardiac-physiology-101")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Lecturio")
	}
	payload := []byte(`{"id":"cardiac-physiology-101","title":"Cardiac Physiology","duration":940,"poster":"https://lecturio.com/p.jpg","content":{"media":[{"label":"1080p","file":"https://cdn.lecturio.com/1080.mp4","width":1920,"height":1080}]}}`)
	info, err := ParseLectureJSON(payload, "cardiac-physiology-101", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Cardiac Physiology" || info.Duration != 940 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
