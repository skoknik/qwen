package ndr

import (
	"net/url"
	"testing"
)

func TestNDRAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.ndr.de/fernsehen/sendungen/extra_3/extra21456.html")
	if !e.Accept(u) {
		t.Fatal("expected NDR URL to be accepted")
	}
	raw := []byte(`{"title":"extra 3 Spezial","duration":1740,"streams":[{"url":"https://ndr.akamaized.net/extra21456/master.m3u8","quality":"hd","type":"hls"}]}`)
	info, err := ParsePlayerJSON(raw, "extra21456", u.String())
	if err != nil {
		t.Fatalf("ParsePlayerJSON error: %v", err)
	}
	if info.Title != "extra 3 Spezial" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
