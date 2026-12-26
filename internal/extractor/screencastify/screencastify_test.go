package screencastify

import (
	"net/url"
	"testing"
)

func TestScreencastifyAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://watch.screencastify.com/v/XyZ987654321")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Screencastify")
	}
	payload := []byte(`{"id":"XyZ987654321","title":"Lesson Recording","duration":310,"thumbnailUrl":"https://scf.com/t.jpg","downloadUrl":"https://cdn.screencastify.com/lesson.mp4"}`)
	info, err := ParseWatchJSON(payload, "XyZ987654321", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Lesson Recording" || info.Duration != 310 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
