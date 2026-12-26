package premiershiprugby

import (
	"net/url"
	"testing"
)

func TestPremiershipRugbyAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.premiershiprugby.com/watch/highlights-saracens-v-harlequins")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"title":"Saracens v Harlequins Highlights","description":"Round 12 highlights","duration":480,"thumbnail":"https://cdn.premiershiprugby.com/t.jpg","hlsUrl":"https://cdn.premiershiprugby.com/r12.m3u8"}`
	info, err := ParseVideoJSON(raw, "highlights-saracens-v-harlequins", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Saracens v Harlequins Highlights" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
