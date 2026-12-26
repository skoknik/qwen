package iheart

import (
	"net/url"
	"testing"
)

func TestIHeartAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	uEp, _ := url.Parse("https://www.iheart.com/podcast/105-stuff-you-should-know-26940277/episode/how-satellites-work-123456789/")
	if !e.Accept(uEp) {
		t.Fatal("expected episode URL to be accepted")
	}
	uLive, _ := url.Parse("https://www.iheart.com/live/z100-1469/")
	if !e.Accept(uLive) {
		t.Fatal("expected live station URL to be accepted")
	}

	epJSON := []byte(`{"episode":{"id":123456789,"title":"How Satellites Work","podcastName":"Stuff You Should Know","duration":2410,"mediaUrl":"https://cdn.iheart.com/ep.mp3","imageUrl":"https://cdn.iheart.com/img.jpg"}}`)
	info, err := ParseEpisodeJSON(epJSON, "123456789", uEp.String())
	if err != nil {
		t.Fatalf("ParseEpisodeJSON error: %v", err)
	}
	if info.Title != "How Satellites Work" || info.Duration != 2410 || len(info.Formats) != 1 {
		t.Fatalf("unexpected episode info: %+v", info)
	}

	liveJSON := []byte(`{"hits":[{"id":1469,"name":"Z100","streams":{"secure_hls_stream":"https://stream.revma.ihrhls.com/zc1469/hls.m3u8"}}]}`)
	liveInfo, err := ParseStationJSON(liveJSON, "1469", uLive.String())
	if err != nil {
		t.Fatalf("ParseStationJSON error: %v", err)
	}
	if !liveInfo.IsLive || len(liveInfo.Formats) != 1 || liveInfo.Formats[0].Protocol != "m3u8" {
		t.Fatalf("unexpected live info: %+v", liveInfo)
	}
}
