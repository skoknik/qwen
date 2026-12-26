package anvato

import (
	"net/url"
	"testing"
)

func TestAnvatoAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://tkx.apis.anvato.net/rest/v2/mcp/video/4123456")
	if !e.Accept(u) {
		t.Fatal("expected Anvato URL to be accepted")
	}
	raw := []byte(`{"title":"Local News Segment","duration":135,"published_urls":[{"embed_url":"https://cdn.anvato.net/4123456/master.m3u8","format":"m3u8-variant","width":1920,"height":1080}]}`)
	info, err := ParseMCPJSON(raw, "4123456", u.String())
	if err != nil {
		t.Fatalf("ParseMCPJSON error: %v", err)
	}
	if info.Title != "Local News Segment" || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
