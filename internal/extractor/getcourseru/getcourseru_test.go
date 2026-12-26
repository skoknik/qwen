package getcourseru

import (
	"net/url"
	"testing"
)

func TestGetCourseRuAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://player.getcourse.ru/pl/fileservice/video/player?v=abc123def")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для GetCourse")
	}
	payload := []byte(`{"videoHash":"abc123def","title":"Урок 1: Введение","duration":2700,"poster":"https://gc.ru/p.jpg","masterPlaylistUrl":"https://cdn.getcourse.ru/abc123def/master.m3u8"}`)
	info, err := ParsePlayerConfigJSON(payload, "abc123def", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Урок 1: Введение" || info.Duration != 2700 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
