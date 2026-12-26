package mux

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://player.mux.com/DS00Spx1CV902MCtPj5WknGlR102V5HFkDe")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParsePlaybackURL(t *testing.T) {
	u, _ := url.Parse("https://player.mux.com/DS00Spx1CV902MCtPj5WknGlR102V5HFkDe?token=abc")
	info, err := ParsePlaybackURL(u)
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.ID != "DS00Spx1CV902MCtPj5WknGlR102V5HFkDe" || info.Formats[0].URL != "https://stream.mux.com/DS00Spx1CV902MCtPj5WknGlR102V5HFkDe.m3u8?token=abc" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
