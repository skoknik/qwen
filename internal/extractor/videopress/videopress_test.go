package videopress

import (
	"net/url"
	"testing"
)

func TestVideoPressAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://videopress.com/v/kUJmAcSf")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для VideoPress")
	}
	payload := []byte(`{"guid":"kUJmAcSf","title":"WordPress Keynote","duration":600000,"poster":"https://videos.files.wordpress.com/kUJmAcSf/p.jpg","file_url_base":{"https":"https://videos.files.wordpress.com/kUJmAcSf/"},"files":{"hd":{"mp4":"keynote_hd.mp4"}}}`)
	info, err := ParseVideoJSON(payload, "kUJmAcSf", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "WordPress Keynote" || info.Duration != 600 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
