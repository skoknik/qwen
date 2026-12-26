package daum

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://v.daum.net/v/20241012123456")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseMovieJSON(t *testing.T) {
	sample := []byte(`{"title":"Seoul News","duration":145,"output_list":[{"profile":"HIGH4","url":"https://cdn.daum.net/720.mp4","height":720}]}`)
	info, err := ParseMovieJSON(sample, "20241012123456", "https://v.daum.net/v/20241012123456")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Seoul News" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
