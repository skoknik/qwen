package yandexdisk

import (
	"net/url"
	"testing"
)

func TestYandexDiskParseResource(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://disk.yandex.ru/i/AbCdEf12345")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL disk.yandex.ru/i/...")
	}

	raw := []byte(`{"name":"lecture.mp4","resource_id":"res-1","file":"https://downloader.disk.yandex.ru/get/lecture.mp4","mime_type":"video/mp4","size":10485760}`)
	info, err := ParseResource(raw, u.String())
	if err != nil {
		t.Fatalf("ParseResource: %v", err)
	}
	if info.Title != "lecture" || info.Formats[0].Filesize != 10485760 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
