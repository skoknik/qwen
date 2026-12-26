package minicurses

import (
	"bytes"
	"strings"
	"testing"
)

func TestFormatTextAndMultilinePrinter(t *testing.T) {
	if got := FormatText("ok", Green, true); got != Green+"ok"+Reset {
		t.Fatalf("FormatText colored = %q", got)
	}
	if got := FormatText("ok", Green, false); got != "ok" {
		t.Fatalf("FormatText plain = %q", got)
	}

	var buf bytes.Buffer
	p := NewMultilinePrinter(&buf, 2, true)
	p.PrintAt(0, "video 50%")
	p.PrintAt(1, "audio 80%")
	out := buf.String()
	if !strings.Contains(out, "\x1b[2A") || !strings.Contains(out, "audio 80%") {
		t.Fatalf("неожиданный ANSI вывод: %q", out)
	}
}
