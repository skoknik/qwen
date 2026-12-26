package kaltura

import (
	"net/url"
	"testing"
)

func TestKalturaParseContextData(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://cdnapisec.kaltura.com/p/269692/sp/26969200/embedIframeJs/uiconf_id/12345?entry_id=1_abc123xy")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL cdnapisec.kaltura.com/p/<id>/...?entry_id=...")
	}
	raw := []byte(`{"entry":{"id":"1_abc123xy","name":"University Seminar","duration":2700,"userId":"prof_smith"},"flavorAssets":[{"id":"1_flav720","width":1280,"height":720,"bitrate":1800,"fileExt":"mp4"}]}`)
	info, err := ParseContextData(raw, "269692", "1_abc123xy", u.String())
	if err != nil {
		t.Fatalf("ParseContextData: %v", err)
	}
	if info.Title != "University Seminar" || len(info.Formats) != 1 || info.Formats[0].Height != 720 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
