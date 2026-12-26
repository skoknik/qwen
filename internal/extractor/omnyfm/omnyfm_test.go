package omnyfm

import (
	"net/url"
	"testing"
)

func TestOmnyFMAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://omny.fm/shows/stuff-you-should-know-1/how-bridges-work")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"Id":"omny-99","Title":"How Bridges Work","Description":"Engineering","DurationSeconds":2845.5,"ImageUrl":"https://www.omnycontent.com/i.jpg","AudioUrl":"https://traffic.omny.fm/d/clips/audio.mp3"}`)
	info, err := ParseClipJSON(raw, "how-bridges-work", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ID != "omny-99" || info.Duration != 2845.5 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
