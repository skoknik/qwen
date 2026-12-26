package wikimedia

import (
	"net/url"
	"testing"
)

func TestWikimediaAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://commons.wikimedia.org/wiki/File:Apollo_11_bootprint.webm")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Wikimedia")
	}
	payload := []byte(`{"query":{"pages":{"123":{"title":"File:Apollo 11 bootprint.webm","videoinfo":[{"url":"https://upload.wikimedia.org/apollo.webm","user":"NASA","duration":42.5,"width":1280,"height":720,"derivatives":[{"src":"https://upload.wikimedia.org/apollo_480p.webm","shorttitle":"480p","width":854,"height":480}]}]}}}}`)
	info, err := ParseAPIJSON(payload, "Apollo_11_bootprint.webm", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Uploader != "NASA" || info.Duration != 42.5 || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
