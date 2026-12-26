package audius

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://audius.co/artist/midnight-synth")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseTrackJSON(t *testing.T) {
	sample := []byte(`{"data":{"id":"D7KyD","title":"Midnight Synth","description":"Electronic","duration":212,"user":{"name":"Artist","handle":"artist"}}}`)
	info, err := ParseTrackJSON(sample, "https://audius.co/artist/midnight-synth")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Midnight Synth" || info.Formats[0].Ext != "mp3" || info.Formats[0].HasVideo {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
