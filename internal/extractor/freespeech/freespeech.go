// Package freespeech — экстрактор Free Speech TV freespeech.org (1-to-1 аналог yt_dlp/extractor/freespeech.py).
package freespeech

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

func (e *Extractor) Name() string { return "freespeech" }

func (e *Extractor) Domains() []string {
	return []string{"freespeech.org", "www.freespeech.org"}
}

var reFSTVPath = regexp.MustCompile(`/stories/([a-z0-9-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reFSTVPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	slug := "freespeech"
	if m := reFSTVPath.FindStringSubmatch(u.Path); m != nil {
		slug = m[1]
	}
	apiURL := fmt.Sprintf("https://freespeech.org/api/stories/%s", url.PathEscape(slug))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("FreeSpeech: %w", err)
	}
	return ParseStoryJSON(raw, slug, u.String())
}

type fstvStory struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLS         string  `json:"hls"`
	MP4         string  `json:"mp4"`
}

// ParseStoryJSON разбирает JSON-метаданные сюжета Free Speech TV.
func ParseStoryJSON(raw, slug, pageURL string) (*model.VideoInfo, error) {
	var s fstvStory
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		return nil, fmt.Errorf("разбор JSON FreeSpeech: %w", err)
	}
	id := slug
	if s.ID != "" {
		id = s.ID
	}
	var formats []model.Format
	if s.HLS != "" {
		formats = append(formats, model.Format{
			ID:       "fstv-hls",
			URL:      s.HLS,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if s.MP4 != "" {
		formats = append(formats, model.Format{
			ID:       "fstv-mp4",
			URL:      s.MP4,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки FreeSpeech %s не найдены", id)
	}
	title := s.Title
	if title == "" {
		title = "Free Speech TV " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: s.Description,
		Duration:    s.Duration,
		Thumbnail:   s.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "freespeech",
		Formats:     formats,
	}, nil
}
