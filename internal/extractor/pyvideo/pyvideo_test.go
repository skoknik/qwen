package pyvideo

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://pyvideo.org/pycon-us-2024/keynote.html")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseTalkHTML(t *testing.T) {
	html := `<h1>PyCon Keynote</h1><a href="https://archive.org/download/pycon2024/keynote.mp4">MP4</a>`
	info, err := ParseTalkHTML(html, "pycon-us-2024/keynote", "https://pyvideo.org/pycon-us-2024/keynote.html")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "PyCon Keynote" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
