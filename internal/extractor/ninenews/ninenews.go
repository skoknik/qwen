// Package ninenews — экстрактор 9News Australia 9news.com.au (1-to-1 аналог yt_dlp/extractor/ninenews.py).
package ninenews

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

func (e *Extractor) Name() string { return "ninenews" }

func (e *Extractor) Domains() []string {
	return []string{"9news.com.au", "www.9news.com.au", "nine.com.au", "www.nine.com.au"}
}

var reNineNewsID = regexp.MustCompile(`/([a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNineNewsID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "ninenews"
	if m := reNineNewsID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := "https://www.9news.com.au/api/video/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("9News API: %w", err)
	}
	return ParseVideoJSON(raw, id, u.String())
}

type nineNewsResp struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	Sources     []struct {
		Src    string `json:"src"`
		Type   string `json:"type"`
		Height int    `json:"height"`
	} `json:"sources"`
}

// ParseVideoJSON разбирает JSON 9News video API.
func ParseVideoJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var r nineNewsResp
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON 9News: %w", err)
	}
	if r.ID != "" {
		id = r.ID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       r.Title,
		Description: r.Description,
		Duration:    r.Duration,
		Thumbnail:   r.Poster,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "ninenews",
	}
	for i, s := range r.Sources {
		if s.Src == "" {
			continue
		}
		proto := "https"
		if s.Type == "application/x-mpegURL" {
			proto = "m3u8"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("9news-%d", i),
			URL:      s.Src,
			Ext:      "mp4",
			Protocol: proto,
			Height:   s.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + s.Height,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки 9News %s не найдены", id)
	}
	return info, nil
}
