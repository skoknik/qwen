package gamedevtv

import (
	"net/url"
	"testing"
)

func TestGameDevTVAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.gamedev.tv/courses/unreal-cpp/lectures/510234")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"id":"510234","title":"Unreal C++ Pointers","duration":810,"thumbnail":"https://cdn.gamedev.tv/i.jpg","streamUrl":"https://cdn.gamedev.tv/510234.m3u8"}`)
	info, err := ParseLectureJSON(raw, "510234", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Unreal C++ Pointers" || info.Duration != 810 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
