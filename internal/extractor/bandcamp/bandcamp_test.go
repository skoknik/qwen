package bandcamp

import (
	"net/url"
	"testing"
)

func TestBandcampParseHTML(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://artist.bandcamp.com/track/synthwave-jam")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL bandcamp track")
	}

	html := `<script data-tralbum="{&quot;id&quot;:99,&quot;artist&quot;:&quot;Synth&quot;,&quot;current&quot;:{&quot;title&quot;:&quot;Jam&quot;},&quot;trackinfo&quot;:[{&quot;id&quot;:101,&quot;title&quot;:&quot;Synthwave Jam&quot;,&quot;duration&quot;:215.5,&quot;file&quot;:{&quot;mp3-128&quot;:&quot;https://t4.bcbits.com/stream/1.mp3&quot;}}]}"></script>`
	info, err := ParseHTML(html, u.String())
	if err != nil {
		t.Fatalf("ParseHTML: %v", err)
	}
	if info.Uploader != "Synth" || len(info.Formats) != 1 || info.Formats[0].Ext != "mp3" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
