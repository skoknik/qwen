// Package zhihu — экстрактор Zhihu ZVideo (Китай) zhihu.com (1-to-1 аналог yt_dlp/extractor/zhihu.py).
package zhihu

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

func (e *Extractor) Name() string { return "zhihu" }

func (e *Extractor) Domains() []string {
	return []string{"zhihu.com", "www.zhihu.com", "video.zhihu.com"}
}

var reZhihuID = regexp.MustCompile(`/(?:zvideo|video)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reZhihuID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reZhihuID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Zhihu из %s", u)
	}
	apiURL := "https://lens.zhihu.com/api/v4/videos/" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Zhihu Lens API: %w", err)
	}
	return ParseLensJSON(raw, m[1], u.String())
}

type zhihuLens struct {
	ID       string  `json:"id"`
	Title    string  `json:"title"`
	Duration float64 `json:"duration"`
	CoverURL string  `json:"cover_url"`
	Playlist map[string]struct {
		PlayURL string `json:"play_url"`
		Format  string `json:"format"`
		Width   int    `json:"width"`
		Height  int    `json:"height"`
	} `json:"playlist"`
}

// ParseLensJSON разбирает JSON lens.zhihu.com API.
func ParseLensJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var v zhihuLens
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON Zhihu: %w", err)
	}
	id := v.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      v.Title,
		Duration:   v.Duration,
		Thumbnail:  v.CoverURL,
		Uploader:   "Zhihu",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "zhihu",
	}
	for label, p := range v.Playlist {
		if p.PlayURL == "" {
			continue
		}
		ext := p.Format
		if ext == "" {
			ext = "mp4"
		}
		proto := "https"
		manifest := ""
		if ext == "m3u8" {
			proto = "m3u8"
			manifest = p.PlayURL
			ext = "mp4"
		}
		info.Formats = append(info.Formats, model.Format{
			ID: label, URL: p.PlayURL, ManifestURL: manifest,
			Ext: ext, Protocol: proto, Width: p.Width, Height: p.Height,
			HasVideo: true, HasAudio: true, Quality: p.Height * 10,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Zhihu %s не найдены", id)
	}
	return info, nil
}
