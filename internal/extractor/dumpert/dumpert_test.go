package dumpert

import (
	"net/url"
	"testing"
)

func TestDumpertAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.dumpert.nl/item/100084521_a1b2c3d4")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Dumpert")
	}
	payload := []byte(`{"items":[{"id":"100084521_a1b2c3d4","title":"Fiets fail","still":"https://dumpert.nl/s.jpg","media":[{"duration":42,"variants":[{"version":"720p","uri":"https://cdn.dumpert.nl/720.mp4"}]}]}]}`)
	info, err := ParseInfoJSON(payload, "100084521_a1b2c3d4", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Fiets fail" || info.Duration != 42 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
