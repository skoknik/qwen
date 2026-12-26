package rutube

import "testing"

func TestParsePlayOptions(t *testing.T) {
	raw := `{
	  "title": "Тестовый ролик",
	  "duration": 125000,
	  "author": {"name": "Автор"},
	  "video_balancer": {"m3u8": "https://video.rutube.ru/playlist.m3u8"}
	}`
	id := "0123456789abcdef0123456789abcdef"
	info, err := ParsePlayOptions([]byte(raw), id)
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Тестовый ролик" || info.Duration != 125 || len(info.Formats) != 1 {
		t.Fatalf("unexpected rutube info: %+v", info)
	}
}
