package theplatform

import (
	"net/url"
	"testing"
)

func TestThePlatformParseSMIL(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://link.theplatform.com/s/dJ5BDC/media/guid/2140479951/abcXYZ123")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL link.theplatform.com/s/...")
	}
	smil := []byte(`<smil><body><seq><switch><video src="https://cdn.theplatform.com/abcXYZ123/master.m3u8" title="Broadcast Clip" abstract="Summary" width="1920" height="1080"/></switch></seq></body></smil>`)
	info, err := ParseSMIL(smil, "abcXYZ123", u.String())
	if err != nil {
		t.Fatalf("ParseSMIL: %v", err)
	}
	if info.Title != "Broadcast Clip" || len(info.Formats) != 1 || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
