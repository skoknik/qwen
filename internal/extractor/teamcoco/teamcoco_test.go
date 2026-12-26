package teamcoco

import (
	"net/url"
	"testing"
)

func TestTeamCocoAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://teamcoco.com/video/conan-clueless-gamer")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"id":"tc-88","title":"Clueless Gamer","teaser":"Conan plays","duration":530,"thumb":"https://cdn.teamcoco.com/i.jpg","hlsUrl":"https://cdn.teamcoco.com/88.m3u8"}`)
	info, err := ParseVideoJSON(raw, "conan-clueless-gamer", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.ID != "tc-88" || info.Duration != 530 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
