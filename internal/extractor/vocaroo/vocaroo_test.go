package vocaroo

import (
	"net/url"
	"testing"
)

func TestVocarooAcceptAndBuild(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://voca.ro/1a2b3c4d5e6f")
	if !e.Accept(u) {
		t.Fatal("expected voca.ro URL to be accepted")
	}
	info := BuildClipInfo("1a2b3c4d5e6f", u.String())
	if info.ID != "1a2b3c4d5e6f" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if info.Formats[0].URL != "https://media1.vocaroo.com/mp3/1a2b3c4d5e6f" {
		t.Fatalf("unexpected media URL: %s", info.Formats[0].URL)
	}
}
