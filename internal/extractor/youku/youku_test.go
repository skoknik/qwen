package youku

import (
	"net/url"
	"testing"
)

func TestYoukuParseUPSJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://v.youku.com/v_show/id_XNjEyMzQ1Njc4MA==.html")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL v.youku.com/v_show/id_...")
	}
	raw := []byte(`{"data":{"video":{"title":"Beijing Tech Tour","seconds":640.5,"username":"YoukuTech"},"stream":[{"stream_type":"mp4hd3v2","m3u8_url":"https://pl-ali.youku.com/playlist/m3u8?vid=XNjEy","width":1920,"height":1080}]}}`)
	info, err := ParseUPSJSON(raw, "XNjEyMzQ1Njc4MA==", u.String())
	if err != nil {
		t.Fatalf("ParseUPSJSON: %v", err)
	}
	if info.Title != "Beijing Tech Tour" || info.Duration != 640 || len(info.Formats) != 1 || info.Formats[0].Height != 1080 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
