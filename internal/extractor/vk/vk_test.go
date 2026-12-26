package vk

import "testing"

func TestParsePlayerHTML(t *testing.T) {
	html := `<script>var playerParams = {"params":[{"md_title":"VK Demo","md_author":"Channel","duration":42,"url720":"https://vkvd.mycdn.me/720.mp4","hls":"https://vkvd.mycdn.me/master.m3u8"}]};</script>`
	info, err := ParsePlayerHTML(html, "-12345_67890", "https://vk.com/video-12345_67890")
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "VK Demo" || len(info.Formats) != 2 {
		t.Fatalf("unexpected vk info: %+v", info)
	}
}
