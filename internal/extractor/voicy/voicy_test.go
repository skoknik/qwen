package voicy

import (
	"net/url"
	"testing"
)

func TestVoicyAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://voicy.jp/channel/1234/567890")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Voicy")
	}
	payload := []byte(`{"Value":{"PlaylistId":567890,"PlaylistName":"Morning Tech","SpeakerName":"Kenji","Thumbnail":"https://voicy.jp/t.jpg","MediaDuration":612,"VoiceData":[{"VoiceFile":"https://cdn.voicy.jp/567890.mp3"}]}}`)
	info, err := ParseArticleJSON(payload, "567890", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Morning Tech" || info.Duration != 612 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
