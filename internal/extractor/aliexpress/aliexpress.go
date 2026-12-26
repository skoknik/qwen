// Package aliexpress — экстрактор AliExpress Live / Product Video aliexpress.com (1-to-1 аналог yt_dlp/extractor/aliexpress.py).
package aliexpress

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "aliexpress" }

func (e *Extractor) Domains() []string {
	return []string{"aliexpress.com", "www.aliexpress.com", "live.aliexpress.com"}
}

var reAliExpressPath = regexp.MustCompile(`/(?:live|item)/([0-9]+)(?:\.html)?`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reAliExpressPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "aliexpress"
	if m := reAliExpressPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("AliExpress: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var reAliJSON = regexp.MustCompile(`(?s)window\.runParams\s*=\s*(\{.*?\});`)

type aliRunParams struct {
	Title    string `json:"title"`
	Poster   string `json:"poster"`
	ReplyURL string `json:"replayUrl"`
	VideoURL string `json:"videoUrl"`
}

// ParsePageHTML разбирает window.runParams страницы AliExpress Live/Item.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	m := reAliJSON.FindStringSubmatch(htmlDoc)
	if m == nil {
		return nil, fmt.Errorf("данные AliExpress %s не найдены", id)
	}
	var p aliRunParams
	if err := json.Unmarshal([]byte(m[1]), &p); err != nil {
		return nil, fmt.Errorf("разбор JSON AliExpress: %w", err)
	}
	streamURL := p.ReplyURL
	if streamURL == "" {
		streamURL = p.VideoURL
	}
	if streamURL == "" {
		return nil, fmt.Errorf("поток AliExpress %s не найден", id)
	}
	title := p.Title
	if title == "" {
		title = "AliExpress " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Thumbnail:  p.Poster,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "aliexpress",
		Formats: []model.Format{{
			ID:       "aliexpress-hls",
			URL:      streamURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
