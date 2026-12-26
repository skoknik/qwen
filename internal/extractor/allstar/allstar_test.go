package allstar

import (
	"net/url"
	"testing"
)

func TestAccept(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://allstar.gg/clip?clip=65a1b2c3d4e5f6")
	if !e.Accept(u) {
		t.Fatal("ожидалось Accept=true")
	}
}

func TestParseClipJSON(t *testing.T) {
	sample := []byte(`{"_id":"65a1b2c3d4e5f6","clipTitle":"CS2 Ace","clipLength":28.5,"clipImageSource":"https://media.allstar.gg/t.jpg","clipLink":"https://media.allstar.gg/ace.mp4","username":"PlayerOne"}`)
	info, err := ParseClipJSON(sample, "65a1b2c3d4e5f6", "https://allstar.gg/clip?clip=65a1b2c3d4e5f6")
	if err != nil {
		t.Fatalf("ошибка разбора: %v", err)
	}
	if info.Title != "CS2 Ace" || info.Uploader != "PlayerOne" || len(info.Formats) != 1 {
		t.Fatalf("неожиданный результат: %+v", info)
	}
}
