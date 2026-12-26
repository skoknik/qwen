// Package aol — экстрактор AOL Video aol.com (1-to-1 аналог yt_dlp/extractor/aol.py).
package aol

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

func (e *Extractor) Name() string { return "aol" }

func (e *Extractor) Domains() []string {
	return []string{"aol.com", "www.aol.com", "on.aol.com"}
}

var reAOLID = regexp.MustCompile(`/video/[^/?#]+/([0-9a-f]{24})|/video/view/[^/?#]+/([0-9a-f]{24})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reAOLID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reAOLID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID AOL из %s", u)
	}
	id := m[1]
	if id == "" {
		id = m[2]
	}
	apiURL := "https://feedapi.b2c.on.aol.com/v1.0/app/videos/aolon/" + id + "/details"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("AOL API: %w", err)
	}
	return ParseDetailsJSON(raw, id, u.String())
}

type aolResp struct {
	Response struct {
		Data struct {
			Title       string  `json:"title"`
			Description string  `json:"description"`
			Duration    float64 `json:"duration"`
			Renditions  []struct {
				URL    string `json:"url"`
				Format string `json:"format"`
				Height int    `json:"height"`
			} `json:"renditions"`
		} `json:"data"`
	} `json:"response"`
}

// ParseDetailsJSON разбирает JSON деталей видео AOL.
func ParseDetailsJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var resp aolResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON AOL: %w", err)
	}
	d := resp.Response.Data
	info := &model.VideoInfo{
		ID:          id,
		Title:       d.Title,
		Description: d.Description,
		Duration:    d.Duration,
		Uploader:    "AOL",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "aol",
	}
	for i, r := range d.Renditions {
		if r.URL == "" {
			continue
		}
		proto := "https"
		quality := 10000 + r.Height
		if r.Format == "m3u8" {
			proto = "m3u8"
			quality = 11080
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("aol-%d", i),
			URL:      r.URL,
			Ext:      "mp4",
			Protocol: proto,
			Height:   r.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  quality,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки AOL %s не найдены", id)
	}
	return info, nil
}
