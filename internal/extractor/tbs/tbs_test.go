package tbs

import (
	"net/url"
	"testing"
)

func TestTBSAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.tbs.com/shows/american-dad/clips/sample-clip")
	if !e.Accept(u) {
		t.Fatal("expected TBS URL to be accepted")
	}
	raw := []byte(`{"props":{"pageProps":{"video":{"mediaId":"tbs-55","title":"Sample Clip","duration":145,"seriesName":"American Dad","streamUrl":"https://cdn.tbs.com/tbs-55/index.m3u8"}}}}`)
	info, err := ParseStateJSON(raw, u.String())
	if err != nil {
		t.Fatalf("ParseStateJSON error: %v", err)
	}
	if info.ID != "tbs-55" || info.Series != "American Dad" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
