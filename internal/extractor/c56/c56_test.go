package c56

import (
	"net/url"
	"testing"
)

func TestC56AcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.56.com/u39/v_OTM0NDA3MTY.html")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"info":{"Subject":"Sample 56 Video","duration":185,"bimg":"https://img.56.com/t.jpg","rfiles":[{"url":"https://v.56.com/clear.mp4","type":"clear"}]}}`
	info, err := ParseVideoJSON(raw, "OTM0NDA3MTY", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Sample 56 Video" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
