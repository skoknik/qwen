package samplefocus

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://samplefocus.com/samples/analog-synth-pad-c-minor")
	if !e.Accept(u) {
		t.Fatal("expected Accept=true")
	}
	bad, _ := url.Parse("https://samplefocus.com/collections")
	if e.Accept(bad) {
		t.Fatal("expected Accept=false")
	}
}

func TestParseSampleJSON(t *testing.T) {
	raw := `{"id":"sf88","name":"Analog Synth Pad","duration":8.2,"sample_mp3_url":"https://cdn.samplefocus.com/sf88.mp3","sample_wav_url":"https://cdn.samplefocus.com/sf88.wav"}`
	info, err := ParseSampleJSON(raw, "analog-synth-pad-c-minor", "https://samplefocus.com/samples/analog-synth-pad-c-minor")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ID != "sf88" || len(info.Formats) != 2 || info.Formats[0].Ext != "wav" {
		t.Fatalf("unexpected info: %+v", info)
	}
	if _, err := ParseSampleJSON(`{}`, "x", "https://samplefocus.com"); err == nil {
		t.Fatal("expected error for missing audio urls")
	}
}
