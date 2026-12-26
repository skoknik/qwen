package linkedin

import (
	"net/url"
	"testing"
)

func TestLinkedInParseHTML(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.linkedin.com/posts/user_activity-7123456789012345678-abcd")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL linkedin.com/posts/...")
	}
	body := `<meta property="og:title" content="Engineering Talk"><video data-sources="[{&quot;src&quot;:&quot;https://dms.licdn.com/v.mp4&quot;,&quot;type&quot;:&quot;video/mp4&quot;,&quot;data-bitrate&quot;:2400000}]"></video>`
	info, err := ParseHTML(body, "7123456789012345678", u.String())
	if err != nil {
		t.Fatalf("ParseHTML: %v", err)
	}
	if info.Title != "Engineering Talk" || len(info.Formats) != 1 || info.Formats[0].TBR != 2400 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
