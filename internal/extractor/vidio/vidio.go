// Package vidio — экстрактор Vidio (Индонезия) vidio.com (1-to-1 аналог yt_dlp/extractor/vidio.py).
package vidio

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

func (e *Extractor) Name() string { return "vidio" }

func (e *Extractor) Domains() []string {
	return []string{"vidio.com", "www.vidio.com", "m.vidio.com"}
}

var reVidioID = regexp.MustCompile(`/(?:watch|embed)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reVidioID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reVidioID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Vidio из %s", u)
	}
	apiURL := "https://www.vidio.com/interactions_stream.json?video_id=" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Vidio API: %w", err)
	}
	return ParseStreamJSON(raw, m[1], u.String())
}

type vidioStream struct {
	ID          int     `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	ImageURL    string  `json:"image_url"`
	ChannelName string  `json:"channel_name"`
	StreamURL   string  `json:"stream_url"`
	MP4URL      string  `json:"mp4_url"`
}

// ParseStreamJSON разбирает JSON потока Vidio.
func ParseStreamJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var s vidioStream
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("разбор JSON Vidio: %w", err)
	}
	id := fallbackID
	if s.ID > 0 {
		id = fmt.Sprintf("%d", s.ID)
	}
	uploader := s.ChannelName
	if uploader == "" {
		uploader = "Vidio"
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       s.Title,
		Description: s.Description,
		Duration:    s.Duration,
		Thumbnail:   s.ImageURL,
		Uploader:    uploader,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "vidio",
	}
	if s.StreamURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "hls", URL: s.StreamURL, ManifestURL: s.StreamURL,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if s.MP4URL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "mp4", URL: s.MP4URL,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Vidio %s не найдены", id)
	}
	return info, nil
}
