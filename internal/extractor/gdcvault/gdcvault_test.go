package gdcvault

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.gdcvault.com/play/1029384/Rendering-Architecture")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseSessionXML(t *testing.T) {
	sample := []byte(`<root><metadata><title>Rendering Architecture</title><speaker>Jane Doe</speaker><MBRVideo><stream>https://cdn.gdcvault.com/master.m3u8</stream></MBRVideo><MP4Video>https://cdn.gdcvault.com/720.mp4</MP4Video></metadata></root>`)
	info, err := ParseSessionXML(sample, "1029384", "https://www.gdcvault.com/play/1029384/Rendering-Architecture")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Rendering Architecture" || info.Uploader != "Jane Doe" || len(info.Formats) != 2 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
