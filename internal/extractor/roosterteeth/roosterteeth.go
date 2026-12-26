// Package roosterteeth — экстрактор Rooster Teeth roosterteeth.com (1-to-1 аналог yt_dlp/extractor/roosterteeth.py).
package roosterteeth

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

func (e *Extractor) Name() string { return "roosterteeth" }

func (e *Extractor) Domains() []string {
	return []string{"roosterteeth.com", "www.roosterteeth.com"}
}

var reRTSlug = regexp.MustCompile(`/watch/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reRTSlug.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reRTSlug.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь slug Rooster Teeth из %s", u)
	}
	slug := m[1]
	apiURL := "https://svod-be.roosterteeth.com/api/v1/episodes/" + url.PathEscape(slug) + "/videos"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Rooster Teeth API: %w", err)
	}
	return ParseVideosJSON(raw, slug, u.String())
}

type rtVideosResp struct {
	Data []struct {
		ID         json.Number `json:"id"`
		Attributes struct {
			URL   string `json:"url"`
			Title string `json:"title"`
		} `json:"attributes"`
	} `json:"data"`
}

// ParseVideosJSON разбирает ответ svod-be.roosterteeth.com/api/v1/episodes/<slug>/videos.
func ParseVideosJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp rtVideosResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Rooster Teeth: %w", err)
	}
	info := &model.VideoInfo{
		ID:         fallbackID,
		Title:      "Rooster Teeth " + fallbackID,
		Uploader:   "Rooster Teeth",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "roosterteeth",
	}
	for i, d := range resp.Data {
		if d.Attributes.URL == "" {
			continue
		}
		if d.Attributes.Title != "" && info.Title == "Rooster Teeth "+fallbackID {
			info.Title = d.Attributes.Title
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("hls-%d", i),
			URL:      d.Attributes.URL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Rooster Teeth %s не найдены", fallbackID)
	}
	return info, nil
}
