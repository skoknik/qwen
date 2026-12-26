package dailymotion

import "testing"

func TestParseMetadata(t *testing.T) {
	raw := `{
	  "id": "x8abcde",
	  "title": "Sample Clip",
	  "duration": 95,
	  "owner": {"screenname": "Creator"},
	  "qualities": {
	    "auto": [{"type": "application/x-mpegURL", "url": "https://cdn.dm.com/master.m3u8"}]
	  }
	}`
	info, err := ParseMetadata([]byte(raw), "x8abcde")
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Sample Clip" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
