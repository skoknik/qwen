package panopto

import (
	"net/url"
	"testing"
)

func TestPanoptoAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://hosted.panopto.com/Panopto/Pages/Viewer.aspx?id=11111111-2222-3333-4444-555555555555")
	if !e.Accept(u) {
		t.Fatal("expected Panopto URL to be accepted")
	}
	raw := []byte(`{"Delivery":{"SessionPublicID":"11111111-2222-3333-4444-555555555555","SessionName":"CS101 Lecture 4","Duration":3120,"Streams":[{"Tag":"MAIN","StreamUrl":"https://cdn.panopto.com/master.m3u8"}]}}`)
	info, err := ParseDeliveryJSON(raw, "11111111-2222-3333-4444-555555555555", u.String())
	if err != nil {
		t.Fatalf("ParseDeliveryJSON error: %v", err)
	}
	if info.Title != "CS101 Lecture 4" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
