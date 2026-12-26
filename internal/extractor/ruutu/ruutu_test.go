package ruutu

import (
	"net/url"
	"testing"
)

func TestRuutuAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.ruutu.fi/video/4123456")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Ruutu")
	}
	xmlData := []byte(`<Playerdata><Clip><ProgramName>Uutiset</ProgramName><EpisodeName>Jakso 1</EpisodeName><Length>1820</Length><MediaFiles><AppleMediaFile>https://cdn.ruutu.fi/4123456.m3u8</AppleMediaFile></MediaFiles></Clip></Playerdata>`)
	info, err := ParseMediaXML(xmlData, "4123456", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Jakso 1" || info.Duration != 1820 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
