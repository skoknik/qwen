package camtasia

import (
	"net/url"
	"testing"
)

func TestCamtasiaAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://techsmith.com/tutorials/intro_config.xml")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Camtasia")
	}
	payload := []byte(`<config><title>Intro Tutorial</title><playlist><file><uri>intro.mp4</uri><width>1920</width><height>1080</height><duration>240</duration></file></playlist></config>`)
	info, err := ParseConfigXML(payload, "https://techsmith.com/tutorials/", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Intro Tutorial" || info.Duration != 240 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
