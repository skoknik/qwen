package downloader

import (
	"bytes"
	"testing"
)

func TestBuildMHTML(t *testing.T) {
	raw := BuildMHTML("Storyboard Demo", []MHTMLPart{
		{URL: "https://example.com/frame0.jpg", ContentType: "image/jpeg", Data: []byte{0xff, 0xd8, 0xff}},
	})
	if !bytes.Contains(raw, []byte("multipart/related")) || !bytes.Contains(raw, []byte("cid:part0")) {
		t.Fatalf("некорректная структура MHTML:\n%s", string(raw))
	}
}
