package uol

import (
	"net/url"
	"testing"
)

func TestUOLAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.uol.com.br/esporte/video/gols-da-rodada-17654321")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"item":{"id":"17654321","title":"Gols da Rodada","duration":260,"thumbLarge":"https://conteudo.imguol.com.br/t.jpg","formats":[{"url":"https://vod.uol.com.br/17654321.mp4","height":720}]}}`)
	info, err := ParseMediaJSON(raw, "17654321", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Gols da Rodada" || info.Duration != 260 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
