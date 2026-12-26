package patreon

import (
	"net/url"
	"testing"
)

func TestPatreonParsePostAPI(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.patreon.com/posts/episode-12-98765432")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL patreon.com/posts/...")
	}
	raw := []byte(`{"data":{"id":"98765432","attributes":{"title":"Episode 12","post_file":{"name":"ep12.mp3","url":"https://c10.patreonusercontent.com/ep12.mp3"}}},"included":[{"type":"user","attributes":{"full_name":"Creator"}}]}`)
	info, err := ParsePostAPI(raw, "98765432", u.String())
	if err != nil {
		t.Fatalf("ParsePostAPI: %v", err)
	}
	if info.Uploader != "Creator" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
