package radiko

import (
	"net/url"
	"testing"
)

func TestRadikoParseStreamXML(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://radiko.jp/#!/live/TBS")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL radiko.jp/#!/live/<station>")
	}
	xmlDoc := []byte(`<urls><url timefree="0"><playlist_create_url>https://f-radiko.smartstream.ne.jp/TBS/_definst_/simul-stream.stream/playlist.m3u8</playlist_create_url></url></urls>`)
	info, err := ParseStreamXML(xmlDoc, "TBS", u.String())
	if err != nil {
		t.Fatalf("ParseStreamXML: %v", err)
	}
	if info.ID != "TBS" || !info.IsLive || len(info.Formats) != 1 || info.Formats[0].Ext != "m4a" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
