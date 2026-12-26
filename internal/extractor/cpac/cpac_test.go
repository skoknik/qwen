package cpac

import (
	"net/url"
	"testing"
)

func TestCPACAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.cpac.ca/episode?id=12345678-1234-1234-1234-123456789abc")
	if !e.Accept(u) {
		t.Fatal("expected CPAC URL to be accepted")
	}
	raw := []byte(`{"data":{"video":{"id":"12345678-1234-1234-1234-123456789abc","titleEn":"Question Period","duration":2700,"hlsUrl":"https://cdn.cpac.ca/qp/master.m3u8"}}}`)
	info, err := ParseEpisodeJSON(raw, "12345678-1234-1234-1234-123456789abc", u.String())
	if err != nil {
		t.Fatalf("ParseEpisodeJSON error: %v", err)
	}
	if info.Title != "Question Period" || info.Duration != 2700 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
