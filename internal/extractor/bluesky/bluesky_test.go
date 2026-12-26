package bluesky

import (
	"net/url"
	"testing"
)

func TestBlueskyParsePostThread(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://bsky.app/profile/golang.org/post/3k12345abc")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL bsky.app/profile/.../post/...")
	}
	raw := []byte(`{"thread":{"post":{"author":{"handle":"golang.org","displayName":"Go"},"record":{"text":"Check out this demo"},"likeCount":42,"embed":{"playlist":"https://video.bsky.app/watch/did/cid/playlist.m3u8","thumbnail":"https://video.bsky.app/t.jpg","aspectRatio":{"width":1920,"height":1080}}}}}`)
	info, err := ParsePostThread(raw, "3k12345abc", u.String())
	if err != nil {
		t.Fatalf("ParsePostThread: %v", err)
	}
	if info.UploaderID != "golang.org" || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
