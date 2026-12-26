package mbn

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.mbn.co.kr/vod/vod_view?bcast_seq_no=1345678")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.mbn.co.kr/schedule")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"MBN News 7","duration":2400,"hls":"https://cdn.mbn.co.kr/1345678.m3u8"}`
	info, err := ParseVideoJSON(raw, "1345678", "https://www.mbn.co.kr/vod/vod_view?bcast_seq_no=1345678")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "MBN News 7" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "1", "https://www.mbn.co.kr"); err == nil {
		t.Fatal("expected error for empty formats")
	}
}
