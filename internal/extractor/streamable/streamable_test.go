package streamable

import (
	"net/url"
	"testing"
)

func TestStreamableParseAPI(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://streamable.com/abc123")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL streamable.com")
	}

	raw := []byte(`{"title":"Goal Replay","thumbnail_url":"//cdn.streamable.com/t.jpg","files":{"mp4":{"url":"//cdn.streamable.com/v.mp4","width":1280,"height":720,"duration":14.5,"size":3000000}}}`)
	info, err := ParseAPI(raw, "abc123")
	if err != nil {
		t.Fatalf("ParseAPI: %v", err)
	}
	if info.Duration != 14.5 || info.Formats[0].URL != "https://cdn.streamable.com/v.mp4" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
