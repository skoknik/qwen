package americastestkitchen

import (
	"net/url"
	"testing"
)

func TestATKAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.americastestkitchen.com/episode/748-perfect-roast-chicken")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"id":"748","title":"Perfect Roast Chicken","duration":1540,"photoUrl":"https://res.cloudinary.com/atk.jpg","hlsUrl":"https://cdn.atk.com/748.m3u8"}`)
	info, err := ParseVideoJSON(raw, "748-perfect-roast-chicken", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ID != "748" || info.Duration != 1540 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
