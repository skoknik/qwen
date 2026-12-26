package unistra

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://utv.unistra.fr/video.php?id_video=154")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://utv.unistra.fr/index.php")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseVideoJSON(t *testing.T) {
	raw := `{"title":"Conférence de physique","duration":3200,"mp4High":"https://utv.unistra.fr/154_hd.mp4","mp4Low":"https://utv.unistra.fr/154_sd.mp4"}`
	info, err := ParseVideoJSON(raw, "154", "https://utv.unistra.fr/video.php?id_video=154")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Conférence de physique" || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseVideoJSON(`{}`, "1", "https://utv.unistra.fr"); err == nil {
		t.Fatal("expected error for empty formats")
	}
}
