package soundgasm

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://soundgasm.net/u/rainmaker/ambient-storm")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseAudioHTML(t *testing.T) {
	html := `<div class="jp-title">Ambient Rain</div><div class="jp-description"><p>Relaxing rain loop</p></div><script>m4a: "https://media.soundgasm.net/sounds/abc123.m4a"</script>`
	info, err := ParseAudioHTML(html, "rainmaker", "ambient-storm", "https://soundgasm.net/u/rainmaker/ambient-storm")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "Ambient Rain" || info.Formats[0].Ext != "m4a" || info.Formats[0].HasVideo {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
