// Package onefootball — экстрактор OneFootball onefootball.com (1-to-1 аналог yt_dlp/extractor/onefootball.py).
package onefootball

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

func (e *Extractor) Name() string { return "onefootball" }

func (e *Extractor) Domains() []string {
	return []string{"onefootball.com", "www.onefootball.com"}
}

var reOFMatch = regexp.MustCompile(`/[a-z]{2}/(?:video|match)/[^/?#]+-(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reOFMatch.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reOFMatch.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID OneFootball из %s", u)
	}
	body, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("OneFootball HTML: %w", err)
	}
	return ParseNextDataHTML(body, m[1], u.String())
}

var reOFNext = regexp.MustCompile(`(?s)<script[^>]+id="__NEXT_DATA__"[^>]*>(\{.*?\})</script>`)

type ofNextData struct {
	Props struct {
		PageProps struct {
			Video struct {
				ID        string  `json:"id"`
				Title     string  `json:"title"`
				Duration  float64 `json:"duration"`
				Thumbnail string  `json:"thumbnail"`
				StreamURL string  `json:"streamUrl"`
			} `json:"video"`
		} `json:"pageProps"`
	} `json:"props"`
}

// ParseNextDataHTML извлекает __NEXT_DATA__ со страницы OneFootball.
func ParseNextDataHTML(html []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	m := reOFNext.FindSubmatch(html)
	if m == nil {
		return nil, fmt.Errorf("__NEXT_DATA__ OneFootball не найден на %s", pageURL)
	}
	var nd ofNextData
	if err := json.Unmarshal(m[1], &nd); err != nil {
		return nil, fmt.Errorf("разбор JSON OneFootball: %w", err)
	}
	v := nd.Props.PageProps.Video
	id := v.ID
	if id == "" {
		id = fallbackID
	}
	if v.StreamURL == "" {
		return nil, fmt.Errorf("поток OneFootball %s не найден", id)
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      v.Title,
		Duration:   v.Duration,
		Thumbnail:  v.Thumbnail,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "onefootball",
		Formats: []model.Format{{
			ID: "hls", URL: v.StreamURL, ManifestURL: v.StreamURL,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		}},
	}, nil
}
