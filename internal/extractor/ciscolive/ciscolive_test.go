package ciscolive

import (
	"net/url"
	"testing"
)

func TestCiscoLiveAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.ciscolive.com/on-demand/on-demand-library.html?search=BRKSEC-2024")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для Cisco Live")
	}
	payload := []byte(`{"sessionID":"BRKSEC-2024","title":"Zero Trust Architecture","duration":3600,"speaker":"Jane Doe","hlsUrl":"https://cdn.ciscolive.com/brksec.m3u8"}`)
	info, err := ParseSessionJSON(payload, "BRKSEC-2024", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Zero Trust Architecture" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
