package funk

import (
	"net/url"
	"testing"
)

func TestFunkAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.funk.net/channel/kurzgesagt-123/space-elevator-987654")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := []byte(`{"entityId":"987654","title":"Space Elevator","shortDescription":"Science","duration":720,"imageUrlLandscape":"https://cdn.funk.net/i.jpg","streamUrl":"https://cdn.funk.net/987654.m3u8"}`)
	info, err := ParseVideoJSON(raw, "987654", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Space Elevator" || info.Duration != 720 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
