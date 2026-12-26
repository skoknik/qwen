package egghead

import (
	"net/url"
	"testing"
)

func TestEggheadAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://egghead.io/lessons/typescript-generics-intro")
	if !e.Accept(u) {
		t.Fatal("expected egghead lesson URL to be accepted")
	}
	raw := []byte(`{"id":8821,"title":"TypeScript Generics","duration":312,"media_urls":{"hls_url":"https://stream.mux.com/abc.m3u8"},"instructor":{"full_name":"Kent Dodds"}}`)
	info, err := ParseLessonJSON(raw, "typescript-generics-intro", u.String())
	if err != nil {
		t.Fatalf("ParseLessonJSON error: %v", err)
	}
	if info.Title != "TypeScript Generics" || info.Uploader != "Kent Dodds" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
