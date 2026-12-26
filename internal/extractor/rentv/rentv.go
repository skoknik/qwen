// Package rentv — экстрактор РЕН ТВ (Россия) ren.tv (1-to-1 аналог yt_dlp/extractor/rentv.py).
package rentv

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

func (e *Extractor) Name() string { return "rentv" }

func (e *Extractor) Domains() []string {
	return []string{"ren.tv", "www.ren.tv"}
}

var reRenTVID = regexp.MustCompile(`/(?:video/embed|news/[^/]+|project/[^/]+)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reRenTVID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reRenTVID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID РЕН ТВ из %s", u)
	}
	apiURL := "https://ren.tv/api/v1/video/" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("РЕН ТВ API: %w", err)
	}
	return ParseVideoJSON(raw, m[1], u.String())
}

type renTVVideo struct {
	ID       int     `json:"id"`
	Title    string  `json:"title"`
	Duration float64 `json:"duration"`
	Poster   string  `json:"poster"`
	Src      []struct {
		Height int    `json:"height"`
		Src    string `json:"src"`
		Type   string `json:"type"`
	} `json:"src"`
}

// ParseVideoJSON разбирает JSON видео РЕН ТВ.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var v renTVVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON РЕН ТВ: %w", err)
	}
	id := fallbackID
	if v.ID > 0 {
		id = fmt.Sprintf("%d", v.ID)
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      v.Title,
		Duration:   v.Duration,
		Thumbnail:  v.Poster,
		Uploader:   "РЕН ТВ",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "rentv",
	}
	for i, s := range v.Src {
		if s.Src == "" {
			continue
		}
		proto := "https"
		manifest := ""
		if s.Type == "application/x-mpegURL" {
			proto = "m3u8"
			manifest = s.Src
		}
		q := s.Height * 10
		if q == 0 {
			q = 10720
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fmt.Sprintf("src-%d", i), URL: s.Src, ManifestURL: manifest,
			Ext: "mp4", Protocol: proto, Height: s.Height,
			HasVideo: true, HasAudio: true, Quality: q,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки РЕН ТВ %s не найдены", id)
	}
	return info, nil
}
