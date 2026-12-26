package telegram

import (
	"net/url"
	"testing"
)

func TestTelegramParseEmbed(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://t.me/telegram/240")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL t.me/<channel>/<id>")
	}
	html := []byte(`<div class="tgme_widget_message_text">Новое видео в Telegram</div><video src="https://cdn4.cdn-telegram.org/file/video.mp4"></video>`)
	info, err := ParseEmbedHTML(html, "telegram", "240", u.String())
	if err != nil {
		t.Fatalf("ParseEmbedHTML: %v", err)
	}
	if info.Title != "Новое видео в Telegram" || len(info.Formats) != 1 || info.Formats[0].URL != "https://cdn4.cdn-telegram.org/file/video.mp4" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
