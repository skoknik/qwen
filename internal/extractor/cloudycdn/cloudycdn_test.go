package cloudycdn

import (
	"net/url"
	"testing"
)

func TestCloudyCDNAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://player.cloudycdn.services/player/site1/vid98765")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"title":"Embedded Broadcast","duration":520,"poster":"https://cdn.cloudycdn.services/p.jpg","hls_url":"https://cdn.cloudycdn.services/vid98765.m3u8"}`
	info, err := ParseMediaJSON(raw, "vid98765", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Embedded Broadcast" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
