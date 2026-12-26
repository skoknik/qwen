package idagio

import (
	"net/url"
	"testing"
)

func TestIdagioAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://app.idagio.com/recordings/12345678")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"result":{"id":"12345678","title":"Symphony No. 9","conductor":"Herbert von Karajan","duration":3960,"imageUrl":"https://cdn.idagio.com/i.jpg","streamUrl":"https://stream.idagio.com/12345678.flac"}}`)
	info, err := ParseRecordingJSON(raw, "12345678", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Symphony No. 9" || info.Artist != "Herbert von Karajan" || info.Duration != 3960 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
