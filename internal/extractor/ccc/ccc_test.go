package ccc

import (
	"net/url"
	"testing"
)

func TestCCCParseEventJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://media.ccc.de/v/38c3-quantum-networking")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL media.ccc.de/v/<slug>")
	}
	raw := []byte(`{"guid":"38c3-001","title":"Quantum Networking","length":3420,"persons":["Alice","Bob"],"recordings":[{"recording_url":"https://cdn.media.ccc.de/38c3/hd.mp4","mime_type":"video/mp4","width":1920,"height":1080,"high_quality":true},{"recording_url":"https://cdn.media.ccc.de/38c3/audio.opus","mime_type":"audio/opus"}]}`)
	info, err := ParseEventJSON(raw, "38c3-quantum-networking", u.String())
	if err != nil {
		t.Fatalf("ParseEventJSON: %v", err)
	}
	if info.Title != "Quantum Networking" || info.Uploader != "Alice, Bob" || len(info.Formats) != 2 || info.Formats[1].Ext != "opus" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
