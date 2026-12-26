package videa

import (
	"net/url"
	"testing"
)

func TestVideaAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://videa.hu/videok/film-animacio/demo-clip-AbCdEfGh12345678")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Videa")
	}
	payload := []byte(`<videa_video><video><title>Demo Clip</title><duration>295</duration><poster_src>https://videa.hu/p.jpg</poster_src></video><video_sources><video_source name="720p" width="1280" height="720">https://cdn.videa.hu/720.mp4</video_source></video_sources></videa_video>`)
	info, err := ParsePlayerXML(payload, "AbCdEfGh12345678", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Demo Clip" || info.Duration != 295 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
