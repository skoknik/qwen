package libraryofcongress

import (
	"net/url"
	"testing"
)

func TestLibraryOfCongressAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.loc.gov/item/90716351/")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	html := `<meta property="og:title" content="Historical Film 1903"><meta property="og:image" content="https://tile.loc.gov/p.jpg"><a href="https://tile.loc.gov/storage-services/90716351.mp4">Download</a>`
	info, err := ParsePageHTML(html, "90716351", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Historical Film 1903" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
