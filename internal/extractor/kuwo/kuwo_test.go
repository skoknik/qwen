package kuwo

import (
	"net/url"
	"testing"
)

func TestKuwoAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.kuwo.cn/play_detail/156789012")
	if !e.Accept(u) {
		t.Fatal("expected Kuwo URL to be accepted")
	}
	raw := []byte(`{"data":{"rid":156789012,"name":"Moonlight Song","artist":"Lin","album":"Night","duration":235,"url":"https://sycdn.kuwo.cn/156789012.mp3"}}`)
	info, err := ParseTrackJSON(raw, "156789012", u.String())
	if err != nil {
		t.Fatalf("ParseTrackJSON error: %v", err)
	}
	if info.Track != "Moonlight Song" || info.Artist != "Lin" || info.Formats[0].Ext != "mp3" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
