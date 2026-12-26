package testurl

import (
	"context"
	"net/url"
	"testing"
)

func TestAcceptAndExtract(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("test:youtube_1")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	info, err := e.Extract(context.Background(), u, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ID != "youtube_1" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, _, err := ParseTestSpec("https://example.com"); err == nil {
		t.Fatal("expected error for invalid spec")
	}
}
