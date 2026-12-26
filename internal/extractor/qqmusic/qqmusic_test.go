package qqmusic

import (
	"net/url"
	"testing"
)

func TestQQMusicParseSongJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://y.qq.com/n/ryqq/songDetail/0039MnYb0qxYhV")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL y.qq.com/n/ryqq/songDetail/<mid>")
	}
	raw := []byte(`{"data":[{"mid":"0039MnYb0qxYhV","title":"Clear Day","interval":269,"album":{"name":"Leaf"},"singer":[{"name":"Jay"}]}],"url":{"102065756":"ws.stream.qqmusic.qq.com/C4000039MnYb0qxYhV.m4a"}}`)
	info, err := ParseSongJSON(raw, "0039MnYb0qxYhV", u.String())
	if err != nil {
		t.Fatalf("ParseSongJSON: %v", err)
	}
	if info.Title != "Clear Day" || info.Artist != "Jay" || len(info.Formats) != 1 || info.Formats[0].Ext != "m4a" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
