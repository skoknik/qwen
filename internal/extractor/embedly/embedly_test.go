package embedly

import (
	"net/url"
	"testing"
)

func TestEmbedlyAcceptAndResolve(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://cdn.embedly.com/widgets/media.html?url=https%3A%2F%2Fvimeo.com%2F123456789")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Embedly")
	}
	target, err := ResolveTargetURL(u)
	if err != nil {
		t.Fatal(err)
	}
	if target != "https://vimeo.com/123456789" {
		t.Fatalf("unexpected target: %s", target)
	}
}
