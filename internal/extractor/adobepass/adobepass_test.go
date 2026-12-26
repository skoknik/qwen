package adobepass

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://sp.auth.adobe.com/api/v1/mediatoken/res_12345")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://sp.auth.adobe.com/status")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseTokenJSON(t *testing.T) {
	raw := `{"resource_id":"res_12345","title":"Authorized Broadcast","mvpd":"Comcast","duration":2640,"stream_url":"https://cdn.auth.adobe.com/res_12345.m3u8"}`
	info, err := ParseTokenJSON(raw, "fallback", "https://sp.auth.adobe.com/api/v1/mediatoken/res_12345")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Uploader != "Comcast" || len(info.Formats) != 1 || info.Duration != 2640 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseTokenJSON(`{}`, "x", "https://sp.auth.adobe.com"); err == nil {
		t.Fatal("expected error for missing streams")
	}
}
