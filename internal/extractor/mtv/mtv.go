// Package mtv — экстрактор MTV mtv.com (1-to-1 аналог yt_dlp/extractor/mtv.py).
package mtv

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

func (e *Extractor) Name() string { return "mtv" }

func (e *Extractor) Domains() []string {
	return []string{"mtv.com", "www.mtv.com", "mtv.co.uk"}
}

var reMTVID = regexp.MustCompile(`/(?:video-clips|episodes|music-videos)/([a-z0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMTVID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reMTVID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID MTV из %s", u)
	}
	id := m[1]
	apiURL := "https://media.mtvnservices.com/pmt/e1/access/index.html?uri=mgid:arc:video:mtv.com:" + id + "&configtype=edge"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("MTV MediaGen API: %w", err)
	}
	return ParseFeedJSON(raw, id, u.String())
}

type mtvFeed struct {
	Feed struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		Items       []struct {
			Title    string  `json:"title"`
			Duration float64 `json:"duration"`
			MediaURL string  `json:"mediaUrl"`
		} `json:"items"`
	} `json:"feed"`
}

// ParseFeedJSON разбирает JSON-фид MTVN Services.
func ParseFeedJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var f mtvFeed
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("разбор JSON MTV: %w", err)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       f.Feed.Title,
		Description: f.Feed.Description,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "mtv",
	}
	for i, it := range f.Feed.Items {
		if it.MediaURL == "" {
			continue
		}
		if info.Title == "" {
			info.Title = it.Title
		}
		if info.Duration == 0 && it.Duration > 0 {
			info.Duration = it.Duration
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("mtv-%d", i),
			URL:      it.MediaURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки MTV %s не найдены", id)
	}
	return info, nil
}
