package kankanews

import (
	"net/url"
	"testing"
)

func TestKankanewsAcceptAndParse(t *testing.T) {
	ex := &Extractor{}
	u, _ := url.Parse("https://www.kankanews.com/detail/9zX123456")
	if !ex.Accept(u) {
		t.Fatal("expected Accept true")
	}
	raw := `{"result":{"title":"Shanghai News Clip","intro":"Evening report","duration":195,"titlepic":"https://img.kankanews.com/t.jpg","videoUrl":"https://domhttp.kksmg.com/9zX123456.mp4"}}`
	info, err := ParseDetailJSON(raw, "9zX123456", u.String())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Title != "Shanghai News Clip" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
