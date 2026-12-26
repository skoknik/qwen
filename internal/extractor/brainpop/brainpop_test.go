package brainpop

import (
	"net/url"
	"testing"
)

func TestBrainPOPAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.brainpop.com/science/space/solarsystem/")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для BrainPOP")
	}
	payload := []byte(`{"id":"solarsystem","title":"Solar System","duration":245,"movie_url":"https://cdn.brainpop.com/solarsystem.mp4","captions_url":"https://cdn.brainpop.com/solarsystem.vtt"}`)
	info, err := ParseMovieJSON(payload, "solarsystem", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Solar System" || len(info.Formats) != 1 || len(info.Subtitles) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
