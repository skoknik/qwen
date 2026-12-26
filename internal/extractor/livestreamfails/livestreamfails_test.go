package livestreamfails

import (
	"net/url"
	"testing"
)

func TestLivestreamFailsAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://livestreamfails.com/clip/164001")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для LivestreamFails")
	}
	payload := []byte(`{"id":"164001","label":"Epic Speedrun Save","videoId":"vid_66123abc","streamer":{"label":"Speedrunner"}}`)
	info, err := ParseClipJSON(payload, "164001", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Epic Speedrun Save" || info.Uploader != "Speedrunner" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
