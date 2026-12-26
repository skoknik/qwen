package kakao

import (
	"net/url"
	"testing"
)

func TestKakaoParseReadyNPlay(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://tv.kakao.com/channel/2653210/cliplink/445566778")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL tv.kakao.com/.../cliplink/...")
	}
	raw := []byte(`{"clipLink":{"displayTitle":"K-Pop Rehearsal","channel":{"name":"MusicCH"},"clip":{"duration":190}},"videoLocation":{"url":"https://cdn.kakao.com/445566778_high.mp4","profile":"HIGH"}}`)
	info, err := ParseReadyNPlay(raw, "445566778", u.String())
	if err != nil {
		t.Fatalf("ParseReadyNPlay: %v", err)
	}
	if info.Title != "K-Pop Rehearsal" || info.Duration != 190 || len(info.Formats) != 1 || info.Formats[0].ID != "HIGH" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
