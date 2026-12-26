package clyp

import (
	"net/url"
	"testing"
)

func TestClypAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://clyp.it/ab12cd34")
	if !e.Accept(u) {
		t.Fatal("expected clyp URL to be accepted")
	}
	raw := []byte(`{"AudioFileId":"ab12cd34","Title":"Synth Demo","Duration":92.4,"SecureMp3Url":"https://audio.clyp.it/ab12cd34.mp3","SecureOggUrl":"https://audio.clyp.it/ab12cd34.ogg","User":{"FirstName":"Alex"}}`)
	info, err := ParseMetadataJSON(raw, "ab12cd34", u.String())
	if err != nil {
		t.Fatalf("ParseMetadataJSON error: %v", err)
	}
	if info.Title != "Synth Demo" || len(info.Formats) != 2 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
