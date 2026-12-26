package ivideon

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.ivideon.com/tv/camera/100-916ca13b5c4ad9f564266424a026386d/0/")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.ivideon.com/pricing/")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestBuildCameraInfo(t *testing.T) {
	info := BuildCameraInfo("100-abc", "0", "https://www.ivideon.com/tv/camera/100-abc/0/")
	if !info.IsLive || info.ID != "100-abc/0" || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
