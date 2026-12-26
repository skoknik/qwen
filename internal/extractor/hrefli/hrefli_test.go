package hrefli

import (
	"context"
	"net/url"
	"testing"
)

func TestAcceptAndUnwrap(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://href.li/?https://example.com/video.mp4")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	info, err := e.Extract(context.Background(), u, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.URL != "https://example.com/video.mp4" {
		t.Fatalf("unexpected target: %q", info.URL)
	}
	bad, _ := url.Parse("https://href.li/")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}
