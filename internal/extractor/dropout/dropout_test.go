package dropout

import (
	"net/url"
	"testing"
)

func TestDropoutAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.dropout.tv/game-changer/season:5/videos/sam-says-2")
	if !e.Accept(u) {
		t.Fatal("expected dropout episode URL to be accepted")
	}
	html := `<meta property="og:title" content="Sam Says 2"><script>window.OTTData = {"video_id":99124,"title":"Sam Says 2","series_title":"Game Changer","duration":2045,"hls_url":"https://vod.vhx.tv/dropout/99124/master.m3u8"};</script>`
	info, err := ParseWatchHTML(html, "sam-says-2", u.String())
	if err != nil {
		t.Fatalf("ParseWatchHTML error: %v", err)
	}
	if info.ID != "99124" || info.Uploader != "Game Changer" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
