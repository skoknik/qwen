// Package pornbox — экстрактор Pornbox pornbox.com (1-to-1 аналог yt_dlp/extractor/pornbox.py).
package pornbox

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

func (e *Extractor) Name() string { return "pornbox" }

func (e *Extractor) Domains() []string {
	return []string{"pornbox.com", "www.pornbox.com"}
}

var rePornboxID = regexp.MustCompile(`/application/watch-page/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePornboxID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "pornbox"
	if m := rePornboxID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://pornbox.com/contents/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Pornbox: %w", err)
	}
	return ParseContentJSON(raw, id, u.String())
}

type pornboxContent struct {
	SceneName string  `json:"scene_name"`
	Runtime   float64 `json:"runtime"`
	Studio    string  `json:"studio"`
	Medias    []struct {
		URL     string `json:"url"`
		Quality string `json:"quality"`
		Height  int    `json:"height"`
	} `json:"medias"`
}

// ParseContentJSON разбирает JSON-метаданные контента Pornbox.
func ParseContentJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var c pornboxContent
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		return nil, fmt.Errorf("разбор JSON Pornbox: %w", err)
	}
	var formats []model.Format
	for i, m := range c.Medias {
		if strings.TrimSpace(m.URL) == "" {
			continue
		}
		ext, proto := "mp4", "https"
		if strings.Contains(m.URL, ".m3u8") {
			ext, proto = "m3u8", "m3u8_native"
		}
		q := m.Height
		if q == 0 {
			q = 720 - i*100
		}
		formats = append(formats, model.Format{
			ID:       fmt.Sprintf("pornbox-%d", i+1),
			URL:      m.URL,
			Ext:      ext,
			Height:   m.Height,
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + q,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки Pornbox %s не найдены", id)
	}
	title := strings.TrimSpace(c.SceneName)
	if title == "" {
		title = "Pornbox " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   c.Studio,
		Duration:   c.Runtime,
		AgeLimit:   18,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "pornbox",
		Formats:    formats,
	}, nil
}
