package nexx

import (
	"net/url"
	"testing"
)

func TestNexxAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://embed.nexx.cloud/747/123456")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"result":{"general":{"title":"Nexx Demo Video","description":"DACH media","runtime":300},"imagedata":{"thumb":"https://cdn.nexx.cloud/t.jpg"},"streamdata":{"hls":"https://cdn.nexx.cloud/747/123456.m3u8"}}}`
	info, err := ParseVideoJSON(raw, "123456", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Nexx Demo Video" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
