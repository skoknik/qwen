package owncloud

import (
	"net/url"
	"testing"
)

func TestOwnCloudAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://demo.owncloud.com/s/AbC123XyZ")
	if !e.Accept(u) {
		t.Fatal("expected ownCloud URL to be accepted")
	}
	html := []byte(`<input type="hidden" id="filename" value="presentation.mkv">`)
	info, err := ParseShareHTML(html, "AbC123XyZ", "https://demo.owncloud.com", u.String())
	if err != nil {
		t.Fatalf("ParseShareHTML error: %v", err)
	}
	if info.Title != "presentation.mkv" || info.Formats[0].Ext != "mkv" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
