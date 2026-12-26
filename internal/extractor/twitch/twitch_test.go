package twitch

import "testing"

func TestParseClipResponse(t *testing.T) {
	raw := `{
	  "data": {
	    "clip": {
	      "slug": "AwesomeClip",
	      "title": "Clutch Play",
	      "durationSeconds": 28,
	      "broadcaster": {"displayName": "Streamer"},
	      "videoQualities": [
	        {"quality": "1080", "sourceURL": "https://clips.twitch.tv/raw.mp4", "frameRate": 60}
	      ],
	      "playbackAccessToken": {"signature": "sig1", "value": "tok1"}
	    }
	  }
	}`
	info, err := ParseClipResponse([]byte(raw), "AwesomeClip")
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Clutch Play" || len(info.Formats) != 1 || info.Formats[0].Height != 1080 {
		t.Fatalf("unexpected clip info: %+v", info)
	}
}
