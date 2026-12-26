package corus

import (
	"net/url"
	"testing"
)

func TestCorusAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://globalnews.ca/video/10123456/evening-update")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Corus")
	}
	payload := []byte(`{"entries":[{"guid":"10123456","title":"Evening Update","pl1$show":"Global National","media$content":[{"plfile$url":"https://cdn.globalnews.ca/v.m3u8","plfile$format":"M3U","plfile$duration":185.5,"plfile$height":1080}]}]}`)
	info, err := ParseFeedJSON(payload, "10123456", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Evening Update" || info.Duration != 185.5 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
