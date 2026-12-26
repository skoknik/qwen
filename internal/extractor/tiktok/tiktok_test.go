package tiktok

import (
	"net/url"
	"testing"
)

func TestTikTokParseHTML(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.tiktok.com/@creator/video/7300000000000000001")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL TikTok")
	}

	html := `<html><script id="__UNIVERSAL_DATA_FOR_REHYDRATION__" type="application/json">{
		"__DEFAULT_SCOPE__": {
			"webapp.video-detail": {
				"itemInfo": {
					"itemStruct": {
						"id": "7300000000000000001",
						"desc": "Short Go clip",
						"author": {"uniqueId": "creator", "nickname": "Go Creator"},
						"video": {"width": 1080, "height": 1920, "duration": 18, "cover": "https://cdn.tt/c.jpg", "playAddr": "https://cdn.tt/v.mp4"},
						"stats": {"playCount": 5000, "diggCount": 420}
					}
				}
			}
		}
	}</script></html>`

	info, err := ParseHTML(html, "7300000000000000001", u.String())
	if err != nil {
		t.Fatalf("ParseHTML: %v", err)
	}
	if info.UploaderID != "creator" || len(info.Formats) != 1 || info.Formats[0].Height != 1920 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
