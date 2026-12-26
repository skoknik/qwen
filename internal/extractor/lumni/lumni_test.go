package lumni

import (
	"net/url"
	"testing"
)

func TestLumniAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.lumni.fr/video/la-revolution-francaise")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Lumni")
	}
	payload := []byte(`{"video":{"url":"https://ftv.fr/video.m3u8","format":"hls"},"meta":{"id":"1234-abcd","title":"La Revolution francaise","duration":420,"image_url":"https://lumni.fr/i.jpg"}}`)
	info, err := ParseVideoJSON(payload, "1234-abcd", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "La Revolution francaise" || info.Duration != 420 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
