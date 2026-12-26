package webvtt

import (
	"strings"
	"testing"
)

func TestParseAndToSRT(t *testing.T) {
	vtt := `WEBVTT
Kind: captions

00:01.000 --> 00:03.500 align:start
<c>Привет,</c> мир!

00:03.500 --> 00:05.000
Привет, мир!

00:05.200 --> 00:08.000
Вторая строка
`
	cues := Parse(vtt)
	if len(cues) != 2 {
		t.Fatalf("want 2 deduplicated cues, got %d: %+v", len(cues), cues)
	}
	if cues[0].End != "00:00:05.000" {
		t.Errorf("expected merged end time, got %s", cues[0].End)
	}

	srt := ToSRT(vtt)
	if !strings.Contains(srt, "00:00:01,000 --> 00:00:05,000") || !strings.Contains(srt, "2\n00:00:05,200") {
		t.Fatalf("unexpected SRT:\n%s", srt)
	}
}
