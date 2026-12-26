package reddit

import "testing"

func TestParsePostJSON(t *testing.T) {
	raw := `[{
	  "data": {
	    "children": [{
	      "data": {
	        "id": "xyz987",
	        "title": "Cute Cat",
	        "author": "redditor",
	        "secure_media": {
	          "reddit_video": {
	            "fallback_url": "https://v.redd.it/abc/DASH_720.mp4",
	            "hls_url": "https://v.redd.it/abc/HLSPlaylist.m3u8",
	            "width": 1280,
	            "height": 720,
	            "duration": 14
	          }
	        }
	      }
	    }]
	  }
	}]`
	info, err := ParsePostJSON([]byte(raw), "https://www.reddit.com/r/cats/comments/xyz987/cute_cat/")
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Cute Cat" || len(info.Formats) != 3 {
		t.Fatalf("unexpected reddit info: %+v", info)
	}
}
