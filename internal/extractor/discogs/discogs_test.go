package discogs

import (
	"net/url"
	"testing"
)

func TestDiscogsAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.discogs.com/release/249504-Rick-Astley-Never-Gonna-Give-You-Up")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Discogs")
	}
	payload := []byte(`{"id":249504,"title":"Never Gonna Give You Up","artists":[{"name":"Rick Astley"}],"videos":[{"uri":"https://www.youtube.com/watch?v=dQw4w9WgXcQ","title":"Official Video","duration":213}]}`)
	info, err := ParseReleaseJSON(payload, "249504", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Uploader != "Rick Astley" || info.Duration != 213 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
