package agora

import (
	"net/url"
	"testing"
)

func TestAgoraAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://wyborcza.pl/10,82983,29123456,wywiad.html")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"title":"Wywiad dnia","description":"Komentarz","duration":640,"poster":"https://bi.im-g.pl/p.jpg","hls":"https://cdn.agora.pl/29123456.m3u8"}`
	info, err := ParseVideoJSON(raw, "29123456", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Wywiad dnia" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
