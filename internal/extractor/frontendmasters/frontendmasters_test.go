package frontendmasters

import (
	"net/url"
	"testing"
)

func TestFrontendMastersAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://frontendmasters.com/courses/complete-go/introduction/")
	if !e.Accept(u) {
		t.Fatal("expected frontendmasters lesson URL to be accepted")
	}
	raw := []byte(`{"title":"Complete Go","lessonData":{"1":{"slug":"introduction","title":"Introduction","duration":420,"sourceBase":"https://api.frontendmasters.com/v1/kabuki/video/1/index.m3u8"}}}`)
	info, err := ParseCourseLessonJSON(raw, "introduction", u.String())
	if err != nil {
		t.Fatalf("ParseCourseLessonJSON error: %v", err)
	}
	if info.Title != "Introduction" || info.Series != "Complete Go" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
