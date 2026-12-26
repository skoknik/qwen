package networking

import "testing"

func TestComputeAcceptKeyRFC6455(t *testing.T) {
	// Тестовый вектор из RFC 6455 §1.3
	got := ComputeAcceptKey("dGhlIHNhbXBsZSBub25jZQ==")
	want := "s3pPLMBiTxaQ9kYGzzhZRbK+xOo="
	if got != want {
		t.Fatalf("ComputeAcceptKey = %q, want %q", got, want)
	}
}

func TestSelectProxyAndMergeHeaders(t *testing.T) {
	p := SelectProxy("https://example.com", map[string]string{
		"http":  "http://127.0.0.1:8080",
		"https": "socks5://127.0.0.1:1080",
	})
	if p != "socks5://127.0.0.1:1080" {
		t.Fatalf("SelectProxy = %q", p)
	}
	m := MergeHeaders(map[string]string{"User-Agent": "A"}, map[string]string{"user-agent": "B"})
	if len(m) != 1 || m["user-agent"] != "B" {
		t.Fatalf("MergeHeaders = %+v", m)
	}
}
