package turner

import (
	"net/url"
	"testing"
)

func TestTurnerBaseIEMatchAndParseCVP(t *testing.T) {
	ie := &TurnerBaseIE{}
	u, _ := url.Parse("https://www.tntdrama.com/videos/clip-12345")
	if !ie.Match(u) {
		t.Fatalf("expected TurnerBaseIE to match %s", u)
	}

	rawXML := `
<video id="cvp_99">
  <headline>Turner CVP Sample</headline>
  <contentId>content_99</contentId>
  <dateCreated uts="1700000000"/>
  <files>
    <file bitrate="1280x720_2500">https://cdn.turner.com/video/1280x720_2500.mp4</file>
    <file bitrate="hls">https://cdn.turner.com/video/master.m3u8</file>
  </files>
</video>`

	info, err := ie.ParseCVPXML(rawXML)
	if err != nil {
		t.Fatalf("ParseCVPXML failed: %v", err)
	}
	if info.ID != "cvp_99" || info.Title != "Turner CVP Sample" || len(info.Formats) != 2 {
		t.Fatalf("unexpected CVP VideoInfo: %+v", info)
	}
	if info.Formats[0].Width != 1280 || info.Formats[0].Height != 720 {
		t.Fatalf("expected 1280x720 format, got %+v", info.Formats[0])
	}
}
