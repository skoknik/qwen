// Package sproutvideo — экстрактор SproutVideo sproutvideo.com (1-to-1 аналог yt_dlp/extractor/sproutvideo.py).
package sproutvideo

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

func (e *Extractor) Name() string { return "sproutvideo" }

func (e *Extractor) Domains() []string {
	return []string{"sproutvideo.com", "videos.sproutvideo.com", "vids.io"}
}

var (
	reSproutID   = regexp.MustCompile(`/(?:embed|videos)/([0-9a-f]+)`)
	reSproutData = regexp.MustCompile(`var\s+dat\s*=\s*'([^']+)'`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSproutID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reSproutID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID SproutVideo из %s", u)
	}
	apiURL := "https://videos.sproutvideo.com/embed/" + m[1] + "/metadata.json"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("SproutVideo API: %w", err)
	}
	return ParseEmbedJSON(raw, m[1], u.String())
}

type sproutEmbed struct {
	ID         string  `json:"id"`
	Title      string  `json:"title"`
	Duration   float64 `json:"duration"`
	Poster     string  `json:"poster_frame_url"`
	HLSURL     string  `json:"hls_url"`
	DownloadMP4 string `json:"download_mp4_url"`
}

// ParseEmbedJSON разбирает JSON конфигурации плеера SproutVideo.
func ParseEmbedJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var e sproutEmbed
	if err := json.Unmarshal(data, &e); err != nil {
		return nil, fmt.Errorf("разбор JSON SproutVideo: %w", err)
	}
	id := e.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      e.Title,
		Duration:   e.Duration,
		Thumbnail:  e.Poster,
		Uploader:   "SproutVideo",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "sproutvideo",
	}
	if e.HLSURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "hls", URL: e.HLSURL, ManifestURL: e.HLSURL,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if e.DownloadMP4 != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "mp4", URL: e.DownloadMP4,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки SproutVideo %s не найдены", id)
	}
	return info, nil
}
