package downloader

import "testing"

func TestParseMasterM3U8(t *testing.T) {
	master := `#EXTM3U
#EXT-X-STREAM-INF:BANDWIDTH=1200000,RESOLUTION=1280x720,FRAME-RATE=30.000,CODECS="avc1.4d401f,mp4a.40.2"
720p/index.m3u8
#EXT-X-STREAM-INF:BANDWIDTH=4500000,RESOLUTION=1920x1080,FRAME-RATE=60.000
https://cdn.example.com/1080p.m3u8
`
	vars, err := ParseMasterM3U8(master, "https://video.example.com/live/master.m3u8")
	if err != nil {
		t.Fatal(err)
	}
	if len(vars) != 2 {
		t.Fatalf("want 2 variants, got %d", len(vars))
	}
	if vars[0].URL != "https://video.example.com/live/720p/index.m3u8" || vars[0].Height != 720 {
		t.Errorf("variant 0 = %+v", vars[0])
	}
	if vars[1].Height != 1080 || vars[1].Bandwidth != 4500000 {
		t.Errorf("variant 1 = %+v", vars[1])
	}
}

func TestParseMediaM3U8(t *testing.T) {
	media := `#EXTM3U
#EXT-X-MAP:URI="init.mp4"
#EXTINF:4.000,
seg1.m4s
#EXTINF:4.500,
seg2.m4s
#EXT-X-ENDLIST
`
	m, err := ParseMediaM3U8(media, "https://cdn.example.com/stream/index.m3u8")
	if err != nil {
		t.Fatal(err)
	}
	if m.InitURL != "https://cdn.example.com/stream/init.mp4" {
		t.Errorf("init = %q", m.InitURL)
	}
	if len(m.Segments) != 2 || m.Segments[1] != "https://cdn.example.com/stream/seg2.m4s" {
		t.Errorf("segments = %+v", m.Segments)
	}
	if m.Duration != 8.5 {
		t.Errorf("duration = %v", m.Duration)
	}
}
