package usanetwork

import (
	"net/url"
	"testing"
)

func TestUSANetworkAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.usanetwork.com/suits/video/best-moments/4210987")
	if !e.Accept(u) {
		t.Fatal("expected USA Network URL to be accepted")
	}
	raw := []byte(`{"guid":"4210987","title":"Best Moments","duration":240,"show":"Suits","hlsUrl":"https://cdn.nbcuni.com/4210987/master.m3u8"}`)
	info, err := ParseMediaJSON(raw, "4210987", u.String())
	if err != nil {
		t.Fatalf("ParseMediaJSON error: %v", err)
	}
	if info.Title != "Best Moments" || info.Series != "Suits" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
