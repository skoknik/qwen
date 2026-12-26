package youtube

import (
	"net/url"
	"testing"
)

func TestParseAndDecipherSignature(t *testing.T) {
	sampleJS := `
var Xy = {
  ab: function(a) { a.reverse(); },
  cd: function(a, b) { a.splice(0, b); },
  ef: function(a, b) { var c = a[0]; a[0] = a[b % a.length]; a[b % a.length] = c; }
};
var zz = function(a){a=a.split("");Xy.ef(a,2);Xy.ab(a,0);Xy.cd(a,1);return a.join("")};
c && d.set("alr", encodeURIComponent(zz(decodeURIComponent(h.s))));
`
	dec, err := ParseDecipherer(sampleJS)
	if err != nil {
		t.Fatal(err)
	}
	// Вход: "abcdef"
	// 1) swap(0, 2) -> "cbadef"
	// 2) reverse()  -> "fedabc"
	// 3) splice(1)  -> "edabc"
	if got := dec.Decipher("abcdef"); got != "edabc" {
		t.Fatalf("Decipher(abcdef) = %q, want %q", got, "edabc")
	}

	cipher := "s=abcdef&sp=sig&url=" + url.QueryEscape("https://rr1.googlevideo.com/videoplayback?itag=22")
	resolved, err := dec.DecipherCipherURL(cipher)
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(resolved)
	if err != nil {
		t.Fatal(err)
	}
	if u.Query().Get("sig") != "edabc" {
		t.Fatalf("expected sig=edabc in %s", resolved)
	}
}

func TestExtractPlayerJSURL(t *testing.T) {
	html := `{"jsUrl":"/s/player/9a8b7c6d/player_ias.vflset/en_US/base.js"}`
	got, err := ExtractPlayerJSURL(html)
	if err != nil {
		t.Fatal(err)
	}
	want := "https://www.youtube.com/s/player/9a8b7c6d/player_ias.vflset/en_US/base.js"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
