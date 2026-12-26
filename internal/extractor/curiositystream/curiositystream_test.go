package curiositystream

import (
	"net/url"
	"testing"
)

func TestCuriosityStreamAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://curiositystream.com/video/1742")
	if !e.Accept(u) {
		t.Fatal("expected curiositystream video URL to be accepted")
	}
	raw := []byte(`{"data":{"id":1742,"title":"Deep Time History","description":"Documentary","duration":3012,"producer":"Flight 33","image_large":"https://cdn.curiositystream.com/1742.jpg","encodings":[{"encoding_id":"enc-hd","master_playlist_url":"https://cdn.curiositystream.com/1742/master.m3u8"}],"closed_captions":[{"code":"en","file":"https://cdn.curiositystream.com/1742/en.vtt"}]}}`)
	info, err := ParseMediaJSON(raw, "1742", u.String())
	if err != nil {
		t.Fatalf("ParseMediaJSON error: %v", err)
	}
	if info.Title != "Deep Time History" || len(info.Formats) != 1 || len(info.Subtitles) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
