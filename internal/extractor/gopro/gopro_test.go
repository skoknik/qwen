package gopro

import (
	"net/url"
	"testing"
)

func TestGoProAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://gopro.com/v/KRm6V12345ab")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для GoPro")
	}
	payload := []byte(`{"id":"KRm6V12345ab","title":"Alpine Descent","source_duration":95000,"thumbnail_url":"https://gopro.com/t.jpg","_embedded":{"variations":[{"label":"source","type":"mp4","width":3840,"height":2160,"url":"https://cdn.gopro.com/source.mp4"}]}}`)
	info, err := ParseMediaJSON(payload, "KRm6V12345ab", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Alpine Descent" || info.Duration != 95 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
