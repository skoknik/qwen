package aeonco

import (
	"net/url"
	"testing"
)

func TestAeonCoAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://aeon.co/videos/how-the-brain-builds-memories")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<script type="application/ld+json">{"@type":"VideoObject","name":"How the Brain Builds Memories","description":"Short doc","thumbnailUrl":"https://images.aeonmedia.co/t.jpg","contentUrl":"https://cdn.aeon.co/brain.mp4"}</script>`
	info, err := ParsePageHTML(html, "how-the-brain-builds-memories", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "How the Brain Builds Memories" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
