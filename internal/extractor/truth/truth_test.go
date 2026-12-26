package truth

import (
	"net/url"
	"testing"
)

func TestTruthAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://truthsocial.com/@user/posts/112233445566")
	if !e.Accept(u) {
		t.Fatal("expected truthsocial post URL to be accepted")
	}
	raw := []byte(`{"id":"112233445566","content":"Update","account":{"username":"u2","display_name":"Account Two"},"media_attachments":[{"id":"att1","type":"video","url":"https://static-assets-1.truthsocial.com/v.mp4"}]}`)
	info, err := ParseStatusJSON(raw, "112233445566", u.String())
	if err != nil {
		t.Fatalf("ParseStatusJSON error: %v", err)
	}
	if info.Uploader != "Account Two" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
