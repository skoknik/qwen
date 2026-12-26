package gotostage

import (
	"net/url"
	"testing"
)

func TestGoToStageAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.gotostage.com/channel/ch1/recording/a1b2c3d4e5f67890")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для GoToStage")
	}
	payload := []byte(`{"assetKey":"a1b2c3d4e5f67890","title":"Cloud Architecture Webinar","duration":3200,"thumbnailUrl":"https://gts.com/t.jpg","formats":[{"formatType":"hls","url":"https://cdn.gotostage.com/a1b2.m3u8","width":1920,"height":1080}]}`)
	info, err := ParseAssetJSON(payload, "a1b2c3d4e5f67890", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Cloud Architecture Webinar" || info.Duration != 3200 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
