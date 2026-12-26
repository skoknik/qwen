// Package teamtreehouse — экстрактор Treehouse teamtreehouse.com (1-to-1 аналог yt_dlp/extractor/teamtreehouse.py).
package teamtreehouse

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

func (e *Extractor) Name() string { return "teamtreehouse" }

func (e *Extractor) Domains() []string {
	return []string{"teamtreehouse.com", "www.teamtreehouse.com"}
}

var reTTHSlug = regexp.MustCompile(`/library/([^/?#]+)`)
var reTTHVideo = regexp.MustCompile(`<video[^>]+data-video-json=["']([^"']+)["']`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTTHSlug.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reTTHSlug.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь slug Treehouse из %s", u)
	}
	id := m[1]
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка Treehouse: %w", err)
	}
	vm := reTTHVideo.FindSubmatch(page)
	if vm == nil {
		return nil, fmt.Errorf("метаданные Treehouse %s не найдены", id)
	}
	return ParseLessonJSON(vm[1], id, u.String())
}

type tthResp struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	Sources     []struct {
		Src    string `json:"src"`
		Label  string `json:"label"`
		Height int    `json:"height"`
	} `json:"sources"`
	Tracks []struct {
		Lang string `json:"srclang"`
		Src  string `json:"src"`
	} `json:"tracks"`
}

// ParseLessonJSON разбирает JSON урока TeamTreehouse.
func ParseLessonJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var resp tthResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Treehouse: %w", err)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       resp.Title,
		Description: resp.Description,
		Duration:    resp.Duration,
		Thumbnail:   resp.Poster,
		Uploader:    "Treehouse",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "teamtreehouse",
	}
	for i, s := range resp.Sources {
		if s.Src == "" {
			continue
		}
		fid := s.Label
		if fid == "" {
			fid = fmt.Sprintf("mp4-%d", i)
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fid,
			URL:      s.Src,
			Ext:      "mp4",
			Protocol: "https",
			Height:   s.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + s.Height,
		})
	}
	for _, tr := range resp.Tracks {
		if tr.Src != "" {
			info.Subtitles = append(info.Subtitles, model.Subtitle{
				Lang: tr.Lang,
				URL:  tr.Src,
				Ext:  "vtt",
			})
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Treehouse %s не найдены", id)
	}
	return info, nil
}
