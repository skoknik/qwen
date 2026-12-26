package alura

import (
	"net/url"
	"testing"
)

func TestAluraAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://cursos.alura.com.br/course/golang-intro/task/88123")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Alura")
	}
	payload := []byte(`[{"quality":"hd","link":"https://video.alura.com.br/88123_hd.mp4"},{"quality":"sd","link":"https://video.alura.com.br/88123_sd.mp4"}]`)
	info, err := ParseVideoSourcesJSON(payload, "88123", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.ID != "88123" || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
