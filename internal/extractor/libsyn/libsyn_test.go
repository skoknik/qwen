package libsyn

import (
	"net/url"
	"testing"
)

func TestLibsynAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://html5-player.libsyn.com/embed/episode/id/26481920/")
	if !e.Accept(u) {
		t.Fatal("expected libsyn embed URL to be accepted")
	}
	html := `<script>var playlistItem = {"id":26481920,"item_title":"Ep 42: Go Networking","show_title":"Systems Cast","media_url":"https://traffic.libsyn.com/secure/syscast/ep42.mp3","thumbnail_url":"https://ssl-static.libsyn.com/p/assets/ep42.jpg"};</script>`
	info, err := ParseEmbedHTML(html, "26481920", u.String())
	if err != nil {
		t.Fatalf("ParseEmbedHTML error: %v", err)
	}
	if info.Title != "Ep 42: Go Networking" || info.Uploader != "Systems Cast" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
