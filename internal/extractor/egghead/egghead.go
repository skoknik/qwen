// Package egghead — экстрактор egghead.io (1-to-1 аналог yt_dlp/extractor/egghead.py).
package egghead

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

func (e *Extractor) Name() string { return "egghead" }

func (e *Extractor) Domains() []string {
	return []string{"egghead.io", "www.egghead.io"}
}

var reEggheadLesson = regexp.MustCompile(`/lessons/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reEggheadLesson.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reEggheadLesson.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь slug egghead из %s", u)
	}
	slug := m[1]
	apiURL := "https://egghead.io/api/v1/lessons/" + url.PathEscape(slug)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("egghead API: %w", err)
	}
	return ParseLessonJSON(raw, slug, u.String())
}

type eggheadLesson struct {
	ID         json.Number `json:"id"`
	Title      string      `json:"title"`
	Summary    string      `json:"summary"`
	Duration   float64     `json:"duration"`
	ThumbURL   string      `json:"thumb_nail"`
	MediaURLs  struct {
		HLSURL  string `json:"hls_url"`
		DASHURL string `json:"dash_url"`
	} `json:"media_urls"`
	Instructor struct {
		FullName string `json:"full_name"`
	} `json:"instructor"`
}

// ParseLessonJSON разбирает JSON урока egghead.io/api/v1/lessons/<slug>.
func ParseLessonJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var l eggheadLesson
	if err := json.Unmarshal(data, &l); err != nil {
		return nil, fmt.Errorf("разбор JSON egghead: %w", err)
	}
	id := l.ID.String()
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       l.Title,
		Description: l.Summary,
		Uploader:    l.Instructor.FullName,
		Duration:    l.Duration,
		Thumbnail:   l.ThumbURL,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "egghead",
	}
	if l.MediaURLs.HLSURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hls",
			URL:      l.MediaURLs.HLSURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if l.MediaURLs.DASHURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "dash",
			URL:      l.MediaURLs.DASHURL,
			Ext:      "mp4",
			Protocol: "dash",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки egghead %s не найдены", id)
	}
	return info, nil
}
