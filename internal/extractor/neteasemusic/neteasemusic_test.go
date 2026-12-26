package neteasemusic

import (
	"net/url"
	"testing"
)

func TestNetEaseMusicAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://music.163.com/#/song?id=186016")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"songs":[{"id":186016,"name":"Qing Hua Ci","duration":239000,"artists":[{"name":"Jay Chou"}],"album":{"name":"On the Run","picUrl":"https://p1.music.126.net/p.jpg"},"mp3Url":"https://m7.music.126.net/186016.mp3"}]}`)
	info, err := ParseSongJSON(raw, "186016", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Qing Hua Ci" || info.Artist != "Jay Chou" || info.Duration != 239 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
