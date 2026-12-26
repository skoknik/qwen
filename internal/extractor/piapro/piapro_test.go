package piapro

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://piapro.jp/t/AbCd1234")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://piapro.jp/music/")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseAudioJSON(t *testing.T) {
	raw := `{"title":"Synth Melody","creator":"ProducerX","duration":241,"audioUrl":"https://cdn.piapro.jp/AbCd1234.mp3"}`
	info, err := ParseAudioJSON(raw, "AbCd1234", "https://piapro.jp/t/AbCd1234")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Uploader != "ProducerX" || len(info.Formats) != 1 || info.Formats[0].HasVideo {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseAudioJSON(`{}`, "x", "https://piapro.jp"); err == nil {
		t.Fatal("expected error for empty audio")
	}
}
