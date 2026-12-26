package generic

import "testing"

func TestParseHTML(t *testing.T) {
	html := `<html><head><title>Demo Page</title>
	<script type="application/ld+json">{"@type":"VideoObject","name":"LD Title","contentUrl":"/media/clip.mp4"}</script>
	</head><body><video><source src="https://cdn.example.com/stream.m3u8"></video></body></html>`

	info, err := ParseHTML(html, "https://example.com/watch")
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "LD Title" || len(info.Formats) != 2 {
		t.Fatalf("unexpected generic info: %+v", info)
	}
	if info.Formats[0].URL != "https://example.com/media/clip.mp4" {
		t.Errorf("resolved URL = %q", info.Formats[0].URL)
	}
	if info.Formats[1].Protocol != "m3u8" {
		t.Errorf("expected m3u8 protocol, got %q", info.Formats[1].Protocol)
	}
}
