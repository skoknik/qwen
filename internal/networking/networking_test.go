package networking

import "testing"

func TestImpersonateProfileAndNormalizeURL(t *testing.T) {
	p, ok := GetProfile("chrome-126")
	if !ok || p.UserAgent == "" {
		t.Fatalf("expected chrome profile, got %+v", p)
	}
	u, err := NormalizeURL("example.com/watch")
	if err != nil || u != "https://example.com/watch" {
		t.Fatalf("NormalizeURL = %q (%v)", u, err)
	}
}
