package loom

import (
	"net/url"
	"testing"
)

func TestLoomParseTranscoded(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.loom.com/share/0123456789abcdef0123456789abcdef")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL loom.com/share/...")
	}
	info, err := ParseTranscoded([]byte(`{"url":"https://cdn.loom.com/sessions/transcoded/demo.mp4"}`), "0123456789abcdef0123456789abcdef", "Product Demo", "", u.String())
	if err != nil {
		t.Fatalf("ParseTranscoded: %v", err)
	}
	if info.Title != "Product Demo" || info.Formats[0].Ext != "mp4" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
