package itprotv

import (
	"net/url"
	"testing"
)

func TestITProTVAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://app.itpro.tv/course/comptia-linux/kernel-modules")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"episode":{"id":"itp-42","title":"Kernel Modules","length":1420,"thumbnail":"https://cdn.itpro.tv/i.jpg","jwPlaylistUrl":"https://cdn.jwplayer.com/manifests/42.m3u8"}}`)
	info, err := ParseEpisodeJSON(raw, "kernel-modules", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ID != "itp-42" || info.Duration != 1420 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
