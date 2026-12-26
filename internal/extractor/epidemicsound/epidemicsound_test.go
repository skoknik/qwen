package epidemicsound

import (
	"net/url"
	"testing"
)

func TestEpidemicSoundAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.epidemicsound.com/track/AbCdEf1234/")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Epidemic Sound")
	}
	payload := []byte(`{"id":991122,"kosmosId":"AbCdEf1234","title":"Midnight Synth","length":195,"cover":"https://es.com/c.jpg","creatives":{"mainArtists":["SynthWave"]},"stems":{"full":{"mp3Url":"https://cdn.epidemicsound.com/full.mp3"}}}`)
	info, err := ParseTrackJSON(payload, "AbCdEf1234", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Midnight Synth" || info.Uploader != "SynthWave" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
