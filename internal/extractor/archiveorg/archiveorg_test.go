package archiveorg

import (
	"net/url"
	"testing"
)

func TestArchiveOrgParseMetadata(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://archive.org/details/BigBuckBunny_124")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL archive.org/details/...")
	}

	raw := []byte(`{"metadata":{"identifier":"BigBuckBunny_124","title":"Big Buck Bunny","creator":"Blender","date":"2008-05-30"},"files":[{"name":"bbb.mp4","format":"MPEG4","size":"123456","length":"596.5","width":"1280","height":"720"},{"name":"meta.xml","format":"Metadata"}]}`)
	info, err := ParseMetadata(raw, "BigBuckBunny_124")
	if err != nil {
		t.Fatalf("ParseMetadata: %v", err)
	}
	if len(info.Formats) != 1 || info.Formats[0].Height != 720 || info.UploadDate != "20080530" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
