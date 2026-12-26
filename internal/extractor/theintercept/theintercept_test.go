package theintercept

import (
	"net/url"
	"testing"
)

func TestTheInterceptAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://theintercept.com/2024/05/15/investigative-film-report/")
	if !e.Accept(u) {
		t.Fatal("expected The Intercept URL to be accepted")
	}
	raw := []byte(`{"resources":{"posts":{"991":{"ID":991,"title":"Investigative Film","duration":640,"video_url":"https://cdn.theintercept.com/video/991.mp4"}}}}`)
	info, err := ParseStoreJSON(raw, "investigative-film-report", u.String())
	if err != nil {
		t.Fatalf("ParseStoreJSON error: %v", err)
	}
	if info.ID != "991" || info.Title != "Investigative Film" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
