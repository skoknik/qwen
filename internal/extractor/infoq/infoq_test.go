package infoq

import (
	"encoding/base64"
	"net/url"
	"testing"
)

func TestInfoQParseWebpage(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.infoq.com/presentations/distributed-consensus-go/")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL infoq.com/presentations/...")
	}
	encoded := base64.StdEncoding.EncodeToString([]byte("https://d1snlc0orfrhj.cloudfront.net/presentation/master.m3u8"))
	htmlDoc := `<html><head><meta property="og:title" content="Distributed Consensus in Go"/></head><body><script>P.s = '` + encoded + `';</script></body></html>`
	info, err := ParseWebpage(htmlDoc, "distributed-consensus-go", u.String())
	if err != nil {
		t.Fatalf("ParseWebpage: %v", err)
	}
	if info.Title != "Distributed Consensus in Go" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
