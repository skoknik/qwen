package ntvcojp

import (
	"net/url"
	"testing"
)

func TestNTVCoJPAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://cu.ntv.co.jp/program_20260401/")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"id":"program_20260401","title":"NTV Special","duration":2820,"thumbnail":"https://cu.ntv.co.jp/i.jpg","streamUrl":"https://cdn.cu.ntv.co.jp/20260401.m3u8"}`)
	info, err := ParseProgramJSON(raw, "program_20260401", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "NTV Special" || info.Duration != 2820 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
