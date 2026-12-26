package ixigua

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.ixigua.com/7123456789012345678")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseHydratedJSON(t *testing.T) {
	sample := []byte(`{"anyVideo":{"gidInformation":{"packerData":{"video":{"title":"Cooking Vlog","video_duration":420,"user_info":{"name":"Chef"},"videoResource":{"normal":{"video_list":{"video_1":{"main_url":"https://v.ixigua.com/720.mp4","vheight":720}}}}}}}}}`)
	info, err := ParseHydratedJSON(sample, "7123456789012345678", "https://www.ixigua.com/7123456789012345678")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Cooking Vlog" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
