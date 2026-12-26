package twitter

import (
	"net/url"
	"testing"
)

func TestTwitterAcceptAndParse(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://x.com/golang/status/1800000000000000001")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL x.com/.../status/...")
	}

	raw := []byte(`{
		"id_str": "1800000000000000001",
		"text": "Go 1.24 release highlights",
		"user": {"name": "Go", "screen_name": "golang"},
		"mediaDetails": [{
			"type": "video",
			"media_url_https": "https://pbs.twimg.com/thumb.jpg",
			"video_info": {
				"duration_millis": 45200,
				"variants": [
					{"bitrate": 2176000, "content_type": "video/mp4", "url": "https://video.twimg.com/ext/1280x720/vid.mp4"},
					{"content_type": "application/x-mpegURL", "url": "https://video.twimg.com/ext/pl.m3u8"}
				]
			}
		}]
	}`)

	info, err := ParseSyndication(raw, "1800000000000000001")
	if err != nil {
		t.Fatalf("ParseSyndication: %v", err)
	}
	if info.UploaderID != "golang" || len(info.Formats) != 2 || info.Formats[0].Height != 720 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
