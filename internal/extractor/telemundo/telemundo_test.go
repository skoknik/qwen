package telemundo

import (
	"net/url"
	"testing"
)

func TestTelemundoAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.telemundo.com/noticias/edicion-noticias-telemundo/video-tmvo9912345")
	if !e.Accept(u) {
		t.Fatal("expected telemundo URL to be accepted")
	}
	html := `<script type="application/json" data-drupal-selector="drupal-settings-json">{"video":{"mpxId":"tmvo9912345","title":"Noticias Telemundo","showName":"Noticias","duration":310,"mediaUrl":"https://link.theplatform.com/s/telemundo/tmvo9912345.m3u8"}}</script>`
	info, err := ParsePageHTML(html, "video-tmvo9912345", u.String())
	if err != nil {
		t.Fatalf("ParsePageHTML error: %v", err)
	}
	if info.ID != "tmvo9912345" || info.Series != "Noticias" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
