package coub

import (
	"net/url"
	"testing"
)

func TestCoubParseAPI(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://coub.com/view/3ab12c")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL coub.com/view/...")
	}

	raw := []byte(`{"permalink":"3ab12c","title":"Loop","duration":10,"channel":{"title":"Maker"},"file_versions":{"share":{"default":"https://cdn.coub.com/share.mp4"},"html5":{"video":{"high":{"url":"https://cdn.coub.com/v.mp4","size":500000}},"audio":{"high":{"url":"https://cdn.coub.com/a.mp3","size":100000}}}}}`)
	info, err := ParseAPI(raw, "3ab12c")
	if err != nil {
		t.Fatalf("ParseAPI: %v", err)
	}
	if len(info.Formats) != 3 || info.Formats[0].ID != "share-mp4" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
