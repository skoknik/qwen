package pluralsight

import (
	"net/url"
	"testing"
)

func TestPluralsightAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://app.pluralsight.com/player?course=go-fundamentals&clip=0")
	if !e.Accept(u) {
		t.Fatal("expected pluralsight player URL to be accepted")
	}
	raw := []byte(`{"title":"Go Fundamentals","urls":[{"url":"https://vid.pluralsight.com/clips/go0.mp4","cdn":"fastly","quality":"1080p"}]}`)
	info, err := ParseViewClipJSON(raw, "0", u.String())
	if err != nil {
		t.Fatalf("ParseViewClipJSON error: %v", err)
	}
	if info.Title != "Go Fundamentals" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
