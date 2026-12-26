package voxmedia

import (
	"net/url"
	"testing"
)

func TestVoxMediaAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.theverge.com/2026/3/15/hardware-review")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Vox Media")
	}
	payload := []byte(`{"uuid":"11223344-aaaa-bbbb-cccc-556677889900","title":"Hardware Review","duration":725,"poster_url":"https://vox-cdn.com/p.jpg","hls_url":"https://volume.vox-cdn.com/video.m3u8"}`)
	info, err := ParseVolumeJSON(payload, "11223344", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Hardware Review" || info.Duration != 725 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
