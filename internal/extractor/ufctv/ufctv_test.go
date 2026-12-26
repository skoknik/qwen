package ufctv

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://ufcfightpass.com/video/412345")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseVODJSON(t *testing.T) {
	sample := []byte(`{"id":412345,"title":"Main Event Replay","description":"Championship bout","duration":1800,"hlsUrl":"https://cdn.ufcfightpass.com/master.m3u8"}`)
	info, err := ParseVODJSON(sample, "412345", "https://ufcfightpass.com/video/412345")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Main Event Replay" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
