// Package nytimes — экстрактор The New York Times nytimes.com/video (1-to-1 аналог yt_dlp/extractor/nytimes.py).
package nytimes

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "nytimes" }

func (e *Extractor) Domains() []string {
	return []string{"nytimes.com", "www.nytimes.com"}
}

var reNYTVideoID = regexp.MustCompile(`/video/[^/]+/(\d{6,})/`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNYTVideoID.MatchString(u.Path) || strings.HasPrefix(u.Path, "/video/")
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := ""
	if m := reNYTVideoID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	if id == "" {
		return nil, fmt.Errorf("не удалось извлечь ID видео NYTimes из %s", u)
	}
	apiURL := "https://www.nytimes.com/svc/video/api/v3/video/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("NYTimes API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type nytVideo struct {
	Headline string `json:"headline"`
	Summary  string `json:"summary"`
	Duration int    `json:"duration"`
	Byline   string `json:"byline"`
	Images   []struct {
		URL string `json:"url"`
	} `json:"images"`
	Renditions []struct {
		URL      string `json:"url"`
		Type     string `json:"type"`
		Width    int    `json:"width"`
		Height   int    `json:"height"`
		Bitrate  int    `json:"bitrate"`
		VideoEnc string `json:"video_encoding"`
	} `json:"renditions"`
}

// ParseVideoJSON разбирает JSON-ответ NYTimes Video API v3.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var v nytVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON NYTimes: %w", err)
	}
	thumb := ""
	if len(v.Images) > 0 {
		thumb = v.Images[0].URL
		if strings.HasPrefix(thumb, "images/") {
			thumb = "https://static01.nyt.com/" + thumb
		}
	}
	dur := v.Duration
	if dur > 10000 {
		dur = dur / 1000
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       v.Headline,
		Description: v.Summary,
		Uploader:    v.Byline,
		Duration:    dur,
		Thumbnail:   thumb,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "nytimes",
	}
	for i, r := range v.Renditions {
		if r.URL == "" {
			continue
		}
		proto := "https"
		ext := "mp4"
		if strings.Contains(r.URL, ".m3u8") || strings.EqualFold(r.Type, "hls") {
			proto = "m3u8"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("nyt-%d", i),
			URL:      r.URL,
			Ext:      ext,
			Protocol: proto,
			Width:    r.Width,
			Height:   r.Height,
			TBR:      float64(r.Bitrate) / 1000.0,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + r.Height,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки NYTimes %s не найдены", id)
	}
	return info, nil
}
