// Package drtalks — экстрактор DrTalks drtalks.com (1-to-1 аналог yt_dlp/extractor/drtalks.py).
package drtalks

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

func (e *Extractor) Name() string { return "drtalks" }

func (e *Extractor) Domains() []string {
	return []string{"drtalks.com", "www.drtalks.com"}
}

var reDrTalksPath = regexp.MustCompile(`/videos/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reDrTalksPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "drtalks"
	if m := reDrTalksPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("DrTalks: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var reDrTalksNext = regexp.MustCompile(`(?s)<script[^>]+id="__NEXT_DATA__"[^>]*>(\{.*?\})</script>`)

type drTalksNext struct {
	Props struct {
		PageProps struct {
			Video struct {
				Title       string  `json:"title"`
				Description string  `json:"description"`
				Duration    float64 `json:"duration"`
				Thumbnail   string  `json:"thumbnail"`
				PlaybackURL string  `json:"playbackUrl"`
			} `json:"video"`
		} `json:"pageProps"`
	} `json:"props"`
}

// ParsePageHTML разбирает __NEXT_DATA__ лекции DrTalks.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	m := reDrTalksNext.FindStringSubmatch(htmlDoc)
	if m == nil {
		return nil, fmt.Errorf("данные DrTalks %s не найдены", id)
	}
	var payload drTalksNext
	if err := json.Unmarshal([]byte(m[1]), &payload); err != nil {
		return nil, fmt.Errorf("разбор JSON DrTalks: %w", err)
	}
	v := payload.Props.PageProps.Video
	if v.PlaybackURL == "" {
		return nil, fmt.Errorf("поток DrTalks %s не найден", id)
	}
	title := v.Title
	if title == "" {
		title = "DrTalks " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "drtalks",
		Formats: []model.Format{{
			ID:       "drtalks-hls",
			URL:      v.PlaybackURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
