package cnbc

import (
	"net/url"
	"testing"
)

func TestCNBCParsePage(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.cnbc.com/video/2025/01/15/fed-rate-decision.html")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL cnbc.com/video/...")
	}
	html := []byte(`<script type="application/ld+json">{"identifier":"700012345","name":"Fed Rate Decision","contentUrl":"https://cdn.cnbc.com/700012345.m3u8"}</script>`)
	info, err := ParsePage(html, u.String())
	if err != nil {
		t.Fatalf("ParsePage: %v", err)
	}
	if info.ID != "700012345" || info.Title != "Fed Rate Decision" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
