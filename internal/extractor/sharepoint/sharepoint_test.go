package sharepoint

import (
	"net/url"
	"testing"
)

func TestSharePointAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://contoso.sharepoint.com/sites/eng/_layouts/15/stream.aspx?id=/sites/eng/demo.mp4")
	if !e.Accept(u) {
		t.Fatal("expected SharePoint URL to be accepted")
	}
	raw := []byte(`{"id":"sp-01","name":"Town Hall Recording.mp4","duration":1920,"author":"Alice","media":{"hlsUrl":"https://contoso.sharepoint.com/hls/sp-01.m3u8","downloadUrl":"https://contoso.sharepoint.com/dl/sp-01.mp4"}}`)
	info, err := ParseFileInfoJSON(raw, u.String())
	if err != nil {
		t.Fatalf("ParseFileInfoJSON error: %v", err)
	}
	if info.Title != "Town Hall Recording.mp4" || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
