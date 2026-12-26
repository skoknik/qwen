package kickstarter

import (
	"net/url"
	"testing"
)

func TestKickstarterParseWebpage(t *testing.T) {
	ext := &Extractor{}
	u, _ := url.Parse("https://www.kickstarter.com/projects/openhw/riscv-handheld")
	if !ext.Accept(u) {
		t.Fatal("должен принимать URL kickstarter.com/projects/<creator>/<slug>")
	}
	htmlDoc := `<html><head><meta property="og:title" content="RISC-V Handheld"/></head><body><source src="https://v.kickstarter.com/123/projects/456/video-h264_high.mp4" type="video/mp4"></body></html>`
	info, err := ParseWebpage(htmlDoc, "riscv-handheld", u.String())
	if err != nil {
		t.Fatalf("ParseWebpage: %v", err)
	}
	if info.Title != "RISC-V Handheld" || len(info.Formats) != 1 || info.Formats[0].Quality != 10720 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
