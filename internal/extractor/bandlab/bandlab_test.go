package bandlab

import (
	"net/url"
	"testing"
)

func TestBandLabAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.bandlab.com/post/11111111-2222-3333-4444-555555555555")
	if !e.Accept(u) {
		t.Fatal("expected bandlab post URL to be accepted")
	}
	raw := []byte(`{"id":"11111111-2222-3333-4444-555555555555","creator":{"name":"SynthWave","username":"synthwave"},"revision":{"song":{"name":"Midnight Drive","picture":{"url":"https://bandlabimages.azureedge.net/cover.jpg"}},"mixdown":{"file":"https://bandlabstorage.blob.core.windows.net/mix.m4a","duration":214.3}}}`)
	info, err := ParsePostJSON(raw, "11111111-2222-3333-4444-555555555555", u.String())
	if err != nil {
		t.Fatalf("ParsePostJSON error: %v", err)
	}
	if info.Title != "Midnight Drive" || info.Uploader != "SynthWave" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
