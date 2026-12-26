package melonvod

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://vod.melon.com/video/detail2.htm?mvId=50261234")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://vod.melon.com/video/list.htm")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"mvName":"Music Video Official","artistName":"K-Pop Artist","playTime":215,"streamUrl":"https://cdn.melon.com/50261234.m3u8"}`
	info, err := ParseVideoJSON(raw, "50261234", "https://vod.melon.com/video/detail2.htm?mvId=50261234")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Uploader != "K-Pop Artist" || len(info.Formats) != 1 || info.Duration != 215 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "1", "https://vod.melon.com"); err == nil {
		t.Fatal("expected error for empty stream")
	}
}
