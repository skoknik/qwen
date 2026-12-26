package peertube

import (
	"net/url"
	"testing"
)

func TestPeerTubeParseVideo(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://framatube.org/w/aBcDeFgHiJk")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL PeerTube /w/...")
	}

	raw := []byte(`{"shortUUID":"aBcDeFgHiJk","name":"Open Source Talk","duration":600,"thumbnailPath":"/static/t.jpg","channel":{"displayName":"Framasoft"},"files":[{"fileUrl":"https://framatube.org/static/1080.mp4","size":50000,"fps":30,"resolution":{"id":1080,"label":"1080p"}}]}`)
	info, err := ParseVideo(raw, "https://framatube.org", u.String())
	if err != nil {
		t.Fatalf("ParseVideo: %v", err)
	}
	if info.Thumbnail != "https://framatube.org/static/t.jpg" || info.Formats[0].Height != 1080 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
