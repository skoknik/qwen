package ted

import (
	"net/url"
	"testing"
)

func TestTEDParseHTML(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.ted.com/talks/sample_talk")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL ted.com/talks/...")
	}
	body := `<script id="__NEXT_DATA__" type="application/json">{"props":{"pageProps":{"videoData":{"id":"1234","title":"Ideas Worth Spreading","presenterDisplayName":"Jane Doe","duration":900,"playerData":"{\"resources\":{\"h264\":[{\"bitrate\":1500,\"file\":\"https://download.ted.com/talks/sample.mp4\"}],\"hls\":{\"stream\":\"https://hls.ted.com/talks/1234.m3u8\"}}}"}}}}</script>`
	info, err := ParseHTML(body, "sample_talk", u.String())
	if err != nil {
		t.Fatalf("ParseHTML: %v", err)
	}
	if info.Uploader != "Jane Doe" || len(info.Formats) != 2 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
