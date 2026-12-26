package box

import (
	"net/url"
	"testing"
)

func TestBoxAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://app.box.com/s/abcdef123456/file/987654321")
	if !e.Accept(u) {
		t.Fatal("expected box shared file URL to be accepted")
	}
	html := `<script>Box.postStreamData = {"/app-api/enduserapp/shared-item":{"id":987654321,"name":"demo.mp4","size":1048576,"downloadUrl":"https://dl.boxcloud.com/d/1/demo.mp4"}};</script>`
	info, err := ParsePageHTML(html, "987654321", u.String())
	if err != nil {
		t.Fatalf("ParsePageHTML error: %v", err)
	}
	if info.Title != "demo.mp4" || len(info.Formats) != 1 || info.Formats[0].Filesize != 1048576 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
