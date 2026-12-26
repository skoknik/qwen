// Package godresource — экстрактор GodResource godresource.com (1-to-1 аналог yt_dlp/extractor/godresource.py).
package godresource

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

func (e *Extractor) Name() string { return "godresource" }

func (e *Extractor) Domains() []string {
	return []string{"godresource.com", "www.godresource.com"}
}

var reGodResourceID = regexp.MustCompile(`/video/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reGodResourceID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "godresource"
	if m := reGodResourceID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://api.godresource.com/api/streams/%s", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("GodResource: %w", err)
	}
	return ParseStreamJSON(raw, id, u.String())
}

type grStream struct {
	Title     string `json:"title"`
	Channel   string `json:"channelName"`
	StreamURL string `json:"streamUrl"`
	IsLive    bool   `json:"isLive"`
	Thumbnail string `json:"thumbnail"`
}

// ParseStreamJSON разбирает JSON-метаданные потока GodResource.
func ParseStreamJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var s grStream
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		return nil, fmt.Errorf("разбор JSON GodResource: %w", err)
	}
	if s.StreamURL == "" {
		return nil, fmt.Errorf("поток GodResource %s не найден", id)
	}
	title := s.Title
	if title == "" {
		title = "GodResource " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   s.Channel,
		Thumbnail:  s.Thumbnail,
		IsLive:     s.IsLive,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "godresource",
		Formats: []model.Format{{
			ID:       "godresource-hls",
			URL:      s.StreamURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
