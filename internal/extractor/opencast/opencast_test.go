package opencast

import (
	"net/url"
	"testing"
)

func TestOpencastAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://stable.opencast.org/play/watch.html?id=aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee")
	if !e.Accept(u) {
		t.Fatal("expected Opencast URL to be accepted")
	}
	raw := []byte(`{"search-results":{"result":{"id":"aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee","dcTitle":"Algorithms Seminar","dcCreator":"Prof. Muller","mediapackage":{"duration":2700000,"media":{"track":[{"id":"t1","url":"https://stable.opencast.org/static/t1.mp4","mimetype":"video/mp4"}]}}}}}`)
	info, err := ParseEpisodeJSON(raw, "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee", u.String())
	if err != nil {
		t.Fatalf("ParseEpisodeJSON error: %v", err)
	}
	if info.Title != "Algorithms Seminar" || info.Duration != 2700 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
