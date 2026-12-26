package groupon

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.groupon.com/deals/gg-promo-tour")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://www.groupon.com/faq")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseDealJSON(t *testing.T) {
	raw := `{"title":"City Tour","videos":[{"media":"https://cdn.groupon.com/tour.mp4"}]}`
	info, err := ParseDealJSON(raw, "gg-promo-tour", "https://www.groupon.com/deals/gg-promo-tour")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "City Tour" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseDealJSON(`{}`, "x", "https://www.groupon.com"); err == nil {
		t.Fatal("expected error for missing videos")
	}
}
