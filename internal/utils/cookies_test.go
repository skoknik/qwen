package utils

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCookiesRoundTrip(t *testing.T) {
	dir := t.TempDir()
	netscape := filepath.Join(dir, "cookies.txt")
	content := "# Netscape HTTP Cookie File\n" +
		".youtube.com\tTRUE\t/\tTRUE\t1893456000\tSID\tabc123\n" +
		"#HttpOnly_.youtube.com\tTRUE\t/\tTRUE\t0\tHSID\thidden\n" +
		"example.com\tFALSE\t/path\tFALSE\t0\tkey\tval\n"
	if err := os.WriteFile(netscape, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	cks, err := LoadCookies(netscape)
	if err != nil {
		t.Fatal(err)
	}
	if len(cks) != 3 {
		t.Fatalf("want 3 cookies, got %d", len(cks))
	}
	if cks[0].Name != "SID" || cks[0].Value != "abc123" || !cks[0].Secure {
		t.Errorf("cookie0: %+v", cks[0])
	}
	if cks[1].Name != "HSID" {
		t.Errorf("HttpOnly prefix not stripped: %+v", cks[1])
	}
	jsonPath := filepath.Join(dir, "cookies.json")
	j := `[{"name":"a","value":"b","domain":".x.com","path":"/","secure":true}]`
	if err := os.WriteFile(jsonPath, []byte(j), 0o644); err != nil {
		t.Fatal(err)
	}
	cks2, err := LoadCookies(jsonPath) // авто-определение формата
	if err != nil || len(cks2) != 1 || cks2[0].Name != "a" {
		t.Fatalf("json cookies: %v %+v", err, cks2)
	}
	// сохранение
	out := filepath.Join(dir, "out.txt")
	if err := SaveCookies(out, cks); err != nil {
		t.Fatal(err)
	}
	again, err := LoadCookiesNetscape(out)
	if err != nil || len(again) != 3 {
		t.Fatalf("roundtrip: %v n=%d", err, len(again))
	}
}
