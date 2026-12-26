package audiomack

import (
	"net/url"
	"testing"
)

func TestAudiomackParseSongAPI(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://audiomack.com/artist/song/my-track")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL audiomack")
	}
	raw := []byte(`{"results":{"id":"999","title":"My Track","artist":"Artist","duration":190,"streaming_url":"https://music.audiomack.com/track.m4a"}}`)
	info, err := ParseSongAPI(raw, "my-track", u.String())
	if err != nil {
		t.Fatalf("ParseSongAPI: %v", err)
	}
	if info.Title != "My Track" || info.Formats[0].Ext != "m4a" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
