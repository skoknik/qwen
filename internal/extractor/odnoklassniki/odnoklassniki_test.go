package odnoklassniki

import (
	"net/url"
	"testing"
)

func TestOdnoklassnikiParseHTML(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://ok.ru/video/1234567890")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL ok.ru/video/...")
	}

	body := `<div data-options="{&quot;flashvars&quot;:{&quot;metadata&quot;:&quot;{\&quot;movie\&quot;:{\&quot;id\&quot;:\&quot;1234567890\&quot;,\&quot;title\&quot;:\&quot;OK Clip\&quot;,\&quot;duration\&quot;:120},\&quot;author\&quot;:{\&quot;name\&quot;:\&quot;Channel\&quot;},\&quot;videos\&quot;:[{\&quot;name\&quot;:\&quot;hd\&quot;,\&quot;url\&quot;:\&quot;https://vd.okcdn.ru/hd.mp4\&quot;}]}&quot;}}"></div>`
	info, err := ParseHTML(body, "1234567890")
	if err != nil {
		t.Fatalf("ParseHTML: %v", err)
	}
	if info.Title != "OK Clip" || len(info.Formats) != 1 || info.Formats[0].Height != 720 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
