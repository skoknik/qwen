package banbye

import (
	"net/url"
	"testing"
)

func TestBanByeAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://banbye.com/watch/v_a1b2c3d4")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"title":"Komentarz wideo","desc":"Dyskusja","duration":1250,"thumb":"https://cdn.banbye.com/p.jpg","playlistUrl":"https://cdn.banbye.com/v_a1b2c3d4.m3u8"}`
	info, err := ParseVideoJSON(raw, "v_a1b2c3d4", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Komentarz wideo" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
