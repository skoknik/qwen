package ichinanalive

import (
	"net/url"
	"testing"
)

func TestIchinanaLiveAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://17.live/ja/live/6302442")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"caption":"Evening Chat","coverPhoto":"https://cdn.17app.co/c.jpg","userInfo":{"displayName":"Mika"},"rtmpUrls":[{"url":"https://live-cdn.17app.co/6302442.flv"}]}`
	info, err := ParseLiveJSON(raw, "6302442", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Evening Chat" || !info.IsLive || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
