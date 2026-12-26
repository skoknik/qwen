package art19

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://art19.com/shows/daily-tech/episodes/12345678-1234-1234-1234-123456789abc")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseEpisodeJSON(t *testing.T) {
	sample := []byte(`{"content":{"episode_title":"Ep 42","series_title":"Daily Tech","episode_summary":"Deep dive","duration":2400,"media":{"mp3":{"url":"https://content.production.cdn.art19.com/ep42.mp3"}}}}`)
	info, err := ParseEpisodeJSON(sample, "12345678-1234-1234-1234-123456789abc", "https://art19.com/episodes/12345678-1234-1234-1234-123456789abc")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Ep 42" || info.Series != "Daily Tech" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
