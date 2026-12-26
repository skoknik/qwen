// Package audimedia — экстрактор Audi MediaCenter audimedia.tv (1-to-1 аналог yt_dlp/extractor/audimedia.py).
package audimedia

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

func (e *Extractor) Name() string { return "audimedia" }

func (e *Extractor) Domains() []string {
	return []string{"audimedia.tv", "www.audimedia.tv"}
}

var reAudiMediaPath = regexp.MustCompile(`/(?:en|de)/vid/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reAudiMediaPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "audimedia"
	if m := reAudiMediaPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://www.audimedia.tv/api/v1/videos/%s", id)
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("AudiMedia: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type audiVideo struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	Streams     []struct {
		URL     string `json:"url"`
		Quality string `json:"quality"`
	} `json:"streams"`
}

// ParseVideoJSON разбирает JSON-метаданные видео Audi MediaCenter.
func ParseVideoJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var v audiVideo
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, fmt.Errorf("разбор JSON AudiMedia: %w", err)
	}
	var formats []model.Format
	for i, s := range v.Streams {
		if s.URL == "" {
			continue
		}
		fid := s.Quality
		if fid == "" {
			fid = fmt.Sprintf("audi-%d", i)
		}
		formats = append(formats, model.Format{
			ID:       fid,
			URL:      s.URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080 - i*100,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки AudiMedia %s не найдены", id)
	}
	title := v.Title
	if title == "" {
		title = "Audi Media " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "audimedia",
		Formats:     formats,
	}, nil
}
