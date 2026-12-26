package nobelprize

import (
	"net/url"
	"testing"
)

func TestNobelPrizeAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.nobelprize.org/prizes/physics/2025/lecture/")
	if !e.Accept(u) {
		t.Fatal("ожидался Accept для NobelPrize")
	}
	payload := []byte(`{"id":"np-2025","title":"Nobel Lecture in Physics","duration":2400,"poster":"https://nobelprize.org/p.jpg","media":[{"src":"https://cdn.nobelprize.org/2025.mp4","type":"video/mp4","height":1080}]}`)
	info, err := ParseMediaJSON(payload, "np-2025", u.String())
	if err != nil {
		t.Fatal(err)
	}
	if info.Title != "Nobel Lecture in Physics" || info.Duration != 2400 || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
