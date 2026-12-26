package compat

import "testing"

func TestCompatUtilsShlexAndEnv(t *testing.T) {
	if got := CompatShlexQuote("simple_file.mp4"); got != "simple_file.mp4" {
		t.Fatalf("unexpected quote for safe token: %q", got)
	}
	if got := CompatShlexQuote("a b'c"); got != `'a b'"'"'c'` {
		t.Fatalf("unexpected quote for unsafe token: %q", got)
	}
	pi := GetPackageInfo("yt_dlp.compat.imghdr")
	if pi.Name != "imghdr" || pi.Package != "yt_dlp.compat" {
		t.Fatalf("unexpected PackageInfo: %+v", pi)
	}
	mod := PassthroughModule("compat", map[string]any{"ok": true})
	if mod.Exports["ok"] != true {
		t.Fatalf("expected passthrough export")
	}
}
