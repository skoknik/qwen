package kick

import (
	"net/url"
	"testing"
)

func TestKickParsers(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://kick.com/video/11111111-2222-3333-4444-555555555555")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL Kick VOD")
	}

	raw := []byte(`{"uuid":"11111111-2222-3333-4444-555555555555","source":"https://stream.kick.com/master.m3u8","livestream":{"session_title":"Go Stream","duration":3600000,"channel":{"slug":"gopher"}}}`)
	info, err := ParseVOD(raw, "")
	if err != nil {
		t.Fatalf("ParseVOD: %v", err)
	}
	if info.Title != "Go Stream" || info.Duration != 3600 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
