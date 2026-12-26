package cookies

import (
	"net/http"
	"path/filepath"
	"testing"
)

func TestJarDomainFilterAndRoundTrip(t *testing.T) {
	jar := &Jar{
		Items: []*http.Cookie{
			{Name: "SID", Value: "abc", Domain: ".youtube.com", Path: "/", Secure: true},
			{Name: "other", Value: "123", Domain: "vimeo.com", Path: "/"},
		},
	}
	yt := jar.ForHost("www.youtube.com")
	if len(yt) != 1 || yt[0].Name != "SID" {
		t.Fatalf("ForHost youtube = %+v", yt)
	}

	p := filepath.Join(t.TempDir(), "cookies.txt")
	if err := jar.SaveNetscape(p); err != nil {
		t.Fatalf("SaveNetscape: %v", err)
	}
	loaded, err := LoadFile(p)
	if err != nil {
		t.Fatalf("LoadFile: %v", err)
	}
	if len(loaded.Items) != 2 {
		t.Fatalf("ожидалось 2 куки, загружено %d", len(loaded.Items))
	}
}
