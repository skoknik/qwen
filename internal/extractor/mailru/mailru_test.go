package mailru

import (
	"net/url"
	"testing"
)

func TestMailruParseMeta(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://my.mail.ru/mail/user1/video/album/42.html")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL my.mail.ru")
	}

	raw := []byte(`{"meta":{"id":"42","title":"Mail Video","duration":65,"poster":"//cdn.mail.ru/p.jpg"},"author":{"name":"User1"},"videos":[{"key":"720p","url":"//cdn.mail.ru/720.mp4"}]}`)
	info, err := ParseMeta(raw, "42", u.String())
	if err != nil {
		t.Fatalf("ParseMeta: %v", err)
	}
	if info.Formats[0].URL != "https://cdn.mail.ru/720.mp4" || info.Formats[0].Height != 720 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
