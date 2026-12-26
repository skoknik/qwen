package soundcloud

import "testing"

func TestParseHydration(t *testing.T) {
	html := `<script>window.__sc_hydration = [{"hydratable":"sound","data":{"id":999111,"title":"Synth Track","duration":185000,"user":{"username":"Artist"},"media":{"transcodings":[{"url":"https://api-v2.soundcloud.com/media/1/stream/progressive","preset":"mp3_0_1","format":{"protocol":"progressive","mime_type":"audio/mpeg"}}]}}];</script>`
	info, refs, err := ParseHydration(html, "https://soundcloud.com/artist/synth-track")
	if err != nil {
		t.Fatal(err)
	}
	if info.ID != "999111" || info.Duration != 185 || len(refs) != 1 {
		t.Fatalf("unexpected result: info=%+v refs=%+v", info, refs)
	}
}
