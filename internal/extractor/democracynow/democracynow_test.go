package democracynow

import (
	"net/url"
	"testing"
)

func TestDemocracyNowAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.democracynow.org/2024/5/20/headlines/global_report")
	if !e.Accept(u) {
		t.Fatal("expected Democracy Now URL to be accepted")
	}
	raw := []byte(`{"title":"Global Report","file":"https://dnyuz.cdn.democracynow.org/2024/dn2024-0520.m3u8","audio":"https://publish.dvlabs.com/democracynow/dn2024-0520.mp3"}`)
	info, err := ParseMediaJSON(raw, "dn-2024-0520", u.String())
	if err != nil {
		t.Fatalf("ParseMediaJSON error: %v", err)
	}
	if info.Title != "Global Report" || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
