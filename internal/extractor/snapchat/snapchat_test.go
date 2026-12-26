package snapchat

import (
	"net/url"
	"testing"
)

func TestSnapchatAcceptAndParse(t *testing.T) {
	e := &Extractor{}
	u, _ := url.Parse("https://www.snapchat.com/spotlight/W7_EDlXWTBiXAEEniNoMPwAAY")
	if !e.Accept(u) {
		t.Fatal("expected snapchat spotlight URL to be accepted")
	}
	html := `<script id="__NEXT_DATA__" type="application/json">{"props":{"pageProps":{"story":{"storyTitle":{"title":"Cool Trick"},"snapList":[{"snapId":{"value":"snap1"},"snapUrls":{"mediaUrl":"https://cf-st.sc-cdn.net/d/video.mp4","mediaPreviewUrl":{"value":"https://cf-st.sc-cdn.net/d/thumb.jpg"}}}]}}}}</script>`
	info, err := ParseNextDataHTML(html, "W7_EDlXWTBiXAEEniNoMPwAAY", u.String())
	if err != nil {
		t.Fatalf("ParseNextDataHTML error: %v", err)
	}
	if info.Title != "Cool Trick" || len(info.Formats) != 1 {
		t.Fatalf("unexpected info: %+v", info)
	}
}
