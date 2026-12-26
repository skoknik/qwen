package beatport

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.beatport.com/track/deep-pulse/18765432")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseTrackJSON(t *testing.T) {
	sample := []byte(`{"track":{"id":18765432,"name":"Deep Pulse","artist":"DJ Nova","length_ms":360000,"sample_url":"https://geo-samples.beatport.com/18765432.mp3"}}`)
	info, err := ParseTrackJSON(sample, "18765432", "https://www.beatport.com/track/deep-pulse/18765432")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Deep Pulse" || info.Duration != 360 || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
