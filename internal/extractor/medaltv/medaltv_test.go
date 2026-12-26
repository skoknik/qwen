package medaltv

import (
	"net/url"
	"testing"
)

func TestMedalTVAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://medal.tv/games/valorant/clips/abc123XYZ")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Medal.tv")
	}
	html := []byte(`<script type="application/ld+json">{"@type":"VideoObject","name":"Ace Clutch","author":{"name":"PlayerOne"},"thumbnailUrl":"https://cdn.medal.tv/t.jpg","contentUrl":"https://cdn.medal.tv/clip.mp4"}</script>`)
	info, err := ParseHydrationHTML(html, "abc123XYZ", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Ace Clutch" || info.Uploader != "PlayerOne" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
