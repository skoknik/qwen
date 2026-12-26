package wordpress

import (
	"net/url"
	"testing"
)

func TestWordPressAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://videopress.com/v/kUJmAcSf")
	if !e.Accept(u) {
		t.Fatal("expected VideoPress URL to be accepted")
	}
	raw := []byte(`{"guid":"kUJmAcSf","title":"WordPress Tutorial","duration":125000,"original":"https://videos.files.wordpress.com/kUJmAcSf/orig.mp4","files":{"hd":{"mp4":"https://videos.files.wordpress.com/kUJmAcSf/hd.mp4"}}}`)
	info, err := ParseVideoPressJSON(raw, "kUJmAcSf", u.String())
	if err != nil {
		t.Fatalf("ParseVideoPressJSON error: %v", err)
	}
	if info.Title != "WordPress Tutorial" || info.Duration != 125 || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
