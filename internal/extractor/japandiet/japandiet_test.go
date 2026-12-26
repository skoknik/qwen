package japandiet

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.shugiintv.go.jp/jp/index.php?ex=VT&deli_id=55123")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.shugiintv.go.jp/contact")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"予算委員会","committee":"衆議院","duration":3600,"hlsManifest":"https://stream.shugiintv.go.jp/55123/index.m3u8"}`
	info, err := ParseVideoJSON(raw, "55123", "https://www.shugiintv.go.jp/jp/index.php?deli_id=55123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Uploader != "衆議院" || len(info.Formats) != 1 || info.Duration != 3600 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "1", "https://shugiintv.go.jp"); err == nil {
		t.Fatal("expected error for empty formats")
	}
}
