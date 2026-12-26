// Package r7 — экстрактор R7 / RecordTV (Бразилия) r7.com (1-to-1 аналог yt_dlp/extractor/r7.py).
package r7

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

func (e *Extractor) Name() string { return "r7" }

func (e *Extractor) Domains() []string {
	return []string{"r7.com", "www.r7.com", "player.r7.com", "noticias.r7.com", "recordtv.r7.com"}
}

var reR7ID = regexp.MustCompile(`(?:/video/i/|/media/)([0-9a-f]{24})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reR7ID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reR7ID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID R7 из %s", u)
	}
	apiURL := "https://player-api.r7.com/video/i/" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("R7 Player API: %w", err)
	}
	return ParseVideoJSON(raw, m[1], u.String())
}

type r7Video struct {
	ID            string  `json:"_id"`
	Title         string  `json:"title"`
	Description   string  `json:"description"`
	MediaDuration float64 `json:"media_duration"`
	Thumb         string  `json:"thumb"`
	MediaURLHLS   string  `json:"media_url_hls"`
	MediaURL      string  `json:"media_url"`
}

// ParseVideoJSON разбирает JSON player-api.r7.com.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var v r7Video
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON R7: %w", err)
	}
	id := v.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		Duration:    v.MediaDuration,
		Thumbnail:   v.Thumb,
		Uploader:    "R7 RecordTV",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "r7",
	}
	if v.MediaURLHLS != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "hls", URL: v.MediaURLHLS, ManifestURL: v.MediaURLHLS,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if v.MediaURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "mp4", URL: v.MediaURL,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки R7 %s не найдены", id)
	}
	return info, nil
}
