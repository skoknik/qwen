package gab

import (
	"net/url"
	"testing"
)

func TestGabAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://gab.com/user/posts/109876543210")
	if !e.Accept(u) {
		t.Fatal("expected gab post URL to be accepted")
	}
	raw := []byte(`{"id":"109876543210","content":"Clip","account":{"username":"u1","display_name":"User One"},"media_attachments":[{"id":"m1","type":"video","url":"https://media.gab.com/m1.mp4","preview_url":"https://media.gab.com/m1.jpg"}]}`)
	info, err := ParseStatusJSON(raw, "109876543210", u.String())
	if err != nil {
		t.Fatalf("ParseStatusJSON error: %v", err)
	}
	if info.Uploader != "User One" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
