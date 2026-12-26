// Package mediastream — экстрактор MediaStream mdstrm.com (1-to-1 аналог yt_dlp/extractor/mediastream.py).
package mediastream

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

func (e *Extractor) Name() string { return "mediastream" }

func (e *Extractor) Domains() []string {
	return []string{"mdstrm.com", "platform.mediastre.am"}
}

var reMediaStreamID = regexp.MustCompile(`/(?:embed|live-stream)/([a-f0-9]{24})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMediaStreamID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "mediastream"
	if m := reMediaStreamID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://mdstrm.com/api/media/%s.json", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("MediaStream: %w", err)
	}
	return ParseMediaJSON(raw, id, u.String())
}

type mdstrmMedia struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	IsLive      bool    `json:"is_live"`
	HLSURL      string  `json:"hls_url"`
	MP4URL      string  `json:"mp4_url"`
}

// ParseMediaJSON разбирает JSON-метаданные медиапотока MediaStream.
func ParseMediaJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var m mdstrmMedia
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return nil, fmt.Errorf("разбор JSON MediaStream: %w", err)
	}
	var formats []model.Format
	if m.HLSURL != "" {
		formats = append(formats, model.Format{
			ID:       "mediastream-hls",
			URL:      m.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if m.MP4URL != "" {
		formats = append(formats, model.Format{
			ID:       "mediastream-mp4",
			URL:      m.MP4URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки MediaStream %s не найдены", id)
	}
	title := m.Title
	if title == "" {
		title = "MediaStream " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: m.Description,
		Duration:    m.Duration,
		Thumbnail:   m.Poster,
		IsLive:      m.IsLive,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "mediastream",
		Formats:     formats,
	}, nil
}
