package prx

import (
	"net/url"
	"testing"
)

func TestPRXAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://beta.prx.org/stories/409123")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"title":"99% Invisible Special","shortDescription":"Design story","duration":1850,"audioUrl":"https://media.prx.org/409123.mp3"}`
	info, err := ParseStoryJSON(raw, "409123", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "99% Invisible Special" || len(info.Formats) != 1 || info.Formats[0].HasVideo {
		t.Fatalf("unexpected info: %+v", info)
	}
}
