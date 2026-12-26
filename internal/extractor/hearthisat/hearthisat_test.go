package hearthisat

import (
	"net/url"
	"testing"
)

func TestHearthisatParseTrackJSON(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://hearthis.at/dj-aurora/deep-house-set-2025/")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL hearthis.at/<artist>/<track>/")
	}
	raw := []byte(`{"id":"9988776","title":"Deep House Set 2025","duration":"3600","stream_url":"https://stream.hearthis.at/9988776/stream.mp3","user":{"username":"DJ Aurora"}}`)
	info, err := ParseTrackJSON(raw, "deep-house-set-2025", u.String())
	if err != nil {
		t.Fatalf("ParseTrackJSON: %v", err)
	}
	if info.Title != "Deep House Set 2025" || info.Duration != 3600 || info.Uploader != "DJ Aurora" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
