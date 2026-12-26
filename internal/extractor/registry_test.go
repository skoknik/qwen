package extractor

import "testing"

func TestIsDirectURL(t *testing.T) {
	yes := []string{
		"https://x.com/a/b.mp4",
		"https://x.com/v.webm?query=1",
		"http://site/file.MKV",
		"https://cdn.site/live/master.m3u8",
	}
	no := []string{
		"https://x.com/watch?v=abc",
		"notaurl",
		"https://x.com/page.html",
		"ftp://x/a.mp4",
	}
	for _, u := range yes {
		if !IsDirectURL(u) {
			t.Errorf("должно быть direct: %s", u)
		}
	}
	for _, u := range no {
		if IsDirectURL(u) {
			t.Errorf("не должно быть direct: %s", u)
		}
	}
}
