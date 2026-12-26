package mit

import (
	"net/url"
	"testing"
)

func TestMITParseWebpage(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://ocw.mit.edu/courses/6-006/resources/lecture-1-algorithmic-thinking/")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL ocw.mit.edu/.../resources/...")
	}
	htmlDoc := `<html><head><meta property="og:title" content="Lecture 1: Algorithmic Thinking"/></head><body><a href="https://archive.org/download/MIT6.006/MIT6_006_lec01_300k.mp4">Download</a></body></html>`
	info, err := ParseWebpage(htmlDoc, "lecture-1-algorithmic-thinking", u.String())
	if err != nil {
		t.Fatalf("ParseWebpage: %v", err)
	}
	if info.Title != "Lecture 1: Algorithmic Thinking" || len(info.Formats) != 1 || info.Formats[0].Ext != "mp4" {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
