package medici

import (
	"net/url"
	"testing"
)

func TestMediciAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.medici.tv/en/concerts/berlin-philharmonic-symphony-no-9")
	if !e.Accept(u) {
		t.Fatal("expected medici.tv URL to be accepted")
	}
	raw := []byte(`{"id":9045,"nom":"Symphony No. 9","duration":4320,"url_hls":"https://cdn.medici.tv/9045/master.m3u8"}`)
	info, err := ParseVideoJSON(raw, "berlin-philharmonic-symphony-no-9", u.String())
	if err != nil {
		t.Fatalf("ParseVideoJSON error: %v", err)
	}
	if info.Title != "Symphony No. 9" || info.Duration != 4320 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
