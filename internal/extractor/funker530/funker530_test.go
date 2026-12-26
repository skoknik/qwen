package funker530

import (
	"net/url"
	"testing"
)

func TestFunker530AcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://funker530.com/video/field-report-2024")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Funker530")
	}
	payload := []byte(`{"id":"f530-99","title":"Field Report","duration":180,"hls_url":"https://cdn.funker530.com/v/master.m3u8"}`)
	info, err := ParseVideoJSON(payload, "field-report-2024", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Field Report" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
