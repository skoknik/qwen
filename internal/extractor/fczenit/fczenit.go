// Package fczenit — экстрактор ФК Зенит fc-zenit.ru (1-to-1 аналог yt_dlp/extractor/fczenit.py).
package fczenit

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

func (e *Extractor) Name() string { return "fczenit" }

func (e *Extractor) Domains() []string {
	return []string{"fc-zenit.ru", "www.fc-zenit.ru", "en.fc-zenit.ru"}
}

var reZenitID = regexp.MustCompile(`/video/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reZenitID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "fczenit"
	if m := reZenitID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := "https://fc-zenit.ru/video/gl" + url.PathEscape(id) + "/?json=1"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("FCZenit API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type zenitVideo struct {
	ID       string  `json:"id"`
	Title    string  `json:"title"`
	Duration float64 `json:"duration"`
	Poster   string  `json:"poster"`
	Qualities []struct {
		URL    string `json:"url"`
		Height int    `json:"height"`
	} `json:"qualities"`
}

// ParseVideoJSON разбирает JSON видео ФК Зенит.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var v zenitVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON FCZenit: %w", err)
	}
	if v.ID != "" {
		id = v.ID
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      v.Title,
		Duration:   v.Duration,
		Thumbnail:  v.Poster,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "fczenit",
	}
	for i, q := range v.Qualities {
		if q.URL == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("zenit-%d", i),
			URL:      q.URL,
			Ext:      "mp4",
			Protocol: "https",
			Height:   q.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + q.Height,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки FCZenit %s не найдены", id)
	}
	return info, nil
}
