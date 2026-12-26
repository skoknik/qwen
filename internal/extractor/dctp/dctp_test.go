package dctp

import (
	"net/url"
	"testing"
)

func TestDctpAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.dctp.tv/filme/die-grosse-oper")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"uuid":"abc","title":"Die große Oper","teaser":"Kulturmagazin","duration_in_ms":600000,"thumbnail":"https://cdn.dctp.tv/t.jpg","hls_url":"https://cdn.dctp.tv/abc.m3u8"}`
	info, err := ParseFilmJSON(raw, "die-grosse-oper", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Die große Oper" || info.Duration != 600 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
