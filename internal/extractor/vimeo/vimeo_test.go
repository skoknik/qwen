package vimeo

import (
	"net/url"
	"testing"
)

func TestVimeoParseConfig(t *testing.T) {
	raw := `{
	  "video": {
	    "id": 76979871,
	    "title": "The New Vimeo Player",
	    "duration": 62,
	    "owner": {"name": "Vimeo Staff"},
	    "thumbs": {"1280": "https://i.vimeocdn.com/video/1280.jpg"}
	  },
	  "request": {
	    "files": {
	      "progressive": [
	        {"url": "https://cdn.vimeo.com/720.mp4", "width": 1280, "height": 720, "fps": 30, "quality": "720p", "mime": "video/mp4"}
	      ],
	      "hls": {
	        "default_cdn": "akfire_interconnect_quic",
	        "cdns": {"akfire_interconnect_quic": {"url": "https://cdn.vimeo.com/master.m3u8"}}
	      }
	    }
	  }
	}`
	info, err := ParseConfig([]byte(raw), "76979871")
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "The New Vimeo Player" || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
	u, _ := url.Parse("https://vimeo.com/76979871")
	e := &Extractor{}
	if !e.Accept(u) {
		t.Error("expected Accept=true")
	}
}
