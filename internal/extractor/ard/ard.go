// Package ard — экстрактор ARD Mediathek ardmediathek.de (1-to-1 аналог yt_dlp/extractor/ard.py).
package ard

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

func (e *Extractor) Name() string { return "ard" }

func (e *Extractor) Domains() []string {
	return []string{"ardmediathek.de", "daserste.de"}
}

var reARDVideo = regexp.MustCompile(`/video/(?:[^/]+/){1,3}([a-zA-Z0-9_-]{10,})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reARDVideo.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reARDVideo.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID ARD Mediathek из %s", u)
	}
	id := m[1]
	apiURL := "https://api.ardmediathek.de/page-gateway/pages/ard/item/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("ARD Mediathek API: %w", err)
	}
	return ParseItemJSON(raw, id, u.String())
}

type ardItem struct {
	Title   string `json:"title"`
	Widgets []struct {
		Title            string `json:"title"`
		Synopsis         string `json:"synopsis"`
		MediaCollection  struct {
			Embedded struct {
				Meta struct {
					Title           string `json:"title"`
					DurationSeconds int    `json:"durationSeconds"`
				} `json:"_meta"`
				Streams []struct {
					Kind  string `json:"kind"`
					Media []struct {
						URL    string `json:"url"`
						Height int    `json:"maxVResolutionPx"`
						Mime   string `json:"mimeType"`
					} `json:"media"`
				} `json:"streams"`
			} `json:"embedded"`
		} `json:"mediaCollection"`
	} `json:"widgets"`
}

// ParseItemJSON разбирает JSON-ответ api.ardmediathek.de/page-gateway/pages/ard/item/<id>.
func ParseItemJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var item ardItem
	if err := json.Unmarshal(data, &item); err != nil {
		return nil, fmt.Errorf("разбор JSON ARD: %w", err)
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      item.Title,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "ard",
	}
	for _, w := range item.Widgets {
		if info.Title == "" && w.Title != "" {
			info.Title = w.Title
		}
		if info.Description == "" && w.Synopsis != "" {
			info.Description = w.Synopsis
		}
		emb := w.MediaCollection.Embedded
		if emb.Meta.DurationSeconds > 0 {
			info.Duration = emb.Meta.DurationSeconds
		}
		for _, s := range emb.Streams {
			for i, m := range s.Media {
				if m.URL == "" {
					continue
				}
				proto := "https"
				if strings.Contains(m.URL, ".m3u8") || strings.Contains(m.Mime, "mpegurl") {
					proto = "m3u8"
				}
				info.Formats = append(info.Formats, model.Format{
					ID:       fmt.Sprintf("ard-%d-%dp", i, m.Height),
					URL:      m.URL,
					Ext:      "mp4",
					Protocol: proto,
					Height:   m.Height,
					HasVideo: true,
					HasAudio: true,
					Quality:  10000 + m.Height,
				})
			}
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки ARD %s не найдены", id)
	}
	return info, nil
}
