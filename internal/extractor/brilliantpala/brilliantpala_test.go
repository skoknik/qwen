package brilliantpala

import (
	"net/url"
	"testing"
)

func TestBrilliantPalaAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://elearn.brilliantpala.org/courses/42/contents/9012")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"title":"Physics Kinematics Lecture 1","description":"JEE preparation","duration":3600,"stream_url":"https://cdn.brilliantpala.org/9012.m3u8"}`
	info, err := ParseContentJSON(raw, "9012", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Physics Kinematics Lecture 1" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
