package filmon

import (
	"net/url"
	"testing"
)

func TestFilmOnAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.filmon.com/vod/view/24869-0-popeye")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"response":{"title":"Popeye Classic","description":"Animated short","length":450,"poster":{"url":"https://cdn.filmon.com/p.jpg"},"streams":{"high":{"url":"https://cdn.filmon.com/24869.m3u8","quality":"high"}}}}`
	info, err := ParseVODJSON(raw, "24869-0-popeye", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Popeye Classic" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
