package ebaumsworld

import (
	"net/url"
	"testing"
)

func TestEBaumsWorldAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.ebaumsworld.com/videos/funny-clip/83367677/")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для eBaum's World")
	}
	xmlData := []byte(`<video><title>Funny Clip</title><description>Classic viral</description><username>ebw</username><image>https://cdn.ebaumsworld.com/t.jpg</image><file>https://cdn.ebaumsworld.com/v.mp4</file></video>`)
	info, err := ParsePlayerXML(xmlData, "83367677", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Funny Clip" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
