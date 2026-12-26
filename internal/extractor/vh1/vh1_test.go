package vh1

import (
	"net/url"
	"testing"
)

func TestVH1AcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.vh1.com/episodes/abc12345/show-episode")
	if !e.Accept(u) {
		t.Fatal("expected vh1 URL to be accepted")
	}
	raw := []byte(`{"feed":{"title":"VH1 Special","items":[{"guid":"g1","title":"Part 1","duration":600,"content":"https://vod.vh1.com/abc12345/master.m3u8"}]}}`)
	info, err := ParseMTVNJSON(raw, "abc12345", u.String())
	if err != nil {
		t.Fatalf("ParseMTVNJSON error: %v", err)
	}
	if info.Title != "VH1 Special" || info.Duration != 600 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
