package rumble

import (
	"net/url"
	"testing"
)

func TestRumbleParseEmbedJS(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://rumble.com/v1abcde-sample-video.html")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL rumble.com/v...")
	}

	raw := []byte(`{"title":"Rumble Talk","duration":300,"author":{"name":"Host"},"ua":{"mp4":{"1080":{"url":"https://sp.rmbl.ws/1080.mp4","meta":{"w":1920,"h":1080,"bitrate":3200}}}}}`)
	info, err := ParseEmbedJS(raw, "v1abcde", u.String())
	if err != nil {
		t.Fatalf("ParseEmbedJS: %v", err)
	}
	if info.Title != "Rumble Talk" || len(info.Formats) != 1 || info.Formats[0].Height != 1080 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
