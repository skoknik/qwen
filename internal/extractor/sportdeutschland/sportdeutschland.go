// Package sportdeutschland — экстрактор Sportdeutschland.TV sportdeutschland.tv (1-to-1 аналог yt_dlp/extractor/sportdeutschland.py).
package sportdeutschland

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

func (e *Extractor) Name() string { return "sportdeutschland" }

func (e *Extractor) Domains() []string {
	return []string{"sportdeutschland.tv", "www.sportdeutschland.tv"}
}

var reSDPath = regexp.MustCompile(`^/([^/]+)/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSDPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reSDPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь путь Sportdeutschland.TV из %s", u)
	}
	apiURL := fmt.Sprintf("https://api.sportdeutschland.tv/api/stateless/frontend/assets/%s/%s", url.PathEscape(m[1]), url.PathEscape(m[2]))
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Sportdeutschland.TV API: %w", err)
	}
	return ParseAssetJSON(raw, m[2], u.String())
}

type sdAsset struct {
	UUID        string  `json:"uuid"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Image       string  `json:"image"`
	Livestream  struct {
		Src string `json:"src"`
	} `json:"livestream"`
	Videos []struct {
		Src string `json:"src"`
	} `json:"videos"`
}

// ParseAssetJSON разбирает JSON api.sportdeutschland.tv.
func ParseAssetJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var a sdAsset
	if err := json.Unmarshal(data, &a); err != nil {
		return nil, fmt.Errorf("разбор JSON Sportdeutschland.TV: %w", err)
	}
	id := a.UUID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       a.Title,
		Description: a.Description,
		Duration:    a.Duration,
		Thumbnail:   a.Image,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "sportdeutschland",
	}
	if a.Livestream.Src != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "live-hls", URL: a.Livestream.Src, ManifestURL: a.Livestream.Src,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	for i, v := range a.Videos {
		if v.Src == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fmt.Sprintf("vod-%d", i), URL: v.Src, ManifestURL: v.Src,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Sportdeutschland.TV %s не найдены", id)
	}
	return info, nil
}
