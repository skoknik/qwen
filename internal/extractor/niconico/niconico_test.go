package niconico

import (
	"net/url"
	"testing"
)

func TestNiconicoParseHTML(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.nicovideo.jp/watch/sm9")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL nicovideo.jp/watch/sm9")
	}
	body := `<div id="js-initial-watch-data" data-api-data="{&quot;video&quot;:{&quot;id&quot;:&quot;sm9&quot;,&quot;title&quot;:&quot;Classic Nico&quot;,&quot;duration&quot;:320},&quot;owner&quot;:{&quot;nickname&quot;:&quot;User&quot;},&quot;media&quot;:{&quot;delivery&quot;:{&quot;movie&quot;:{&quot;session&quot;:{&quot;urls&quot;:[{&quot;url&quot;:&quot;https://dmc.nico/master.m3u8&quot;}]}}}}}"></div>`
	info, err := ParseHTML(body, "sm9")
	if err != nil {
		t.Fatalf("ParseHTML: %v", err)
	}
	if info.Title != "Classic Nico" || info.Formats[0].Protocol != "m3u8" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
