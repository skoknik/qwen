// Package listennotes — экстрактор Listen Notes listennotes.com (1-to-1 аналог yt_dlp/extractor/listennotes.py).
package listennotes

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

func (e *Extractor) Name() string { return "listennotes" }

func (e *Extractor) Domains() []string {
	return []string{"listennotes.com", "www.listennotes.com"}
}

var (
	reLNPath = regexp.MustCompile(`/podcasts/[^/]+/[^/]+-([a-zA-Z0-9_-]+)/?$`)
	reLNData = regexp.MustCompile(`(?s)<script[^>]+id="original-content"[^>]*>(\{.*?\})</script>`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reLNPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reLNPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Listen Notes из %s", u)
	}
	raw, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("Listen Notes HTML: %w", err)
	}
	dm := reLNData.FindSubmatch(raw)
	if dm == nil {
		return nil, fmt.Errorf("JSON эпизода Listen Notes %s не найден", m[1])
	}
	return ParseEpisodeJSON(dm[1], m[1], u.String())
}

type lnEpisode struct {
	UUID        string  `json:"uuid"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	AudioLength float64 `json:"audio_length"`
	Thumbnail   string  `json:"thumbnail"`
	Podcast     string  `json:"podcast_title"`
	Audio       string  `json:"audio"`
}

// ParseEpisodeJSON разбирает JSON подкаст-эпизода Listen Notes.
func ParseEpisodeJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var ep lnEpisode
	if err := json.Unmarshal(data, &ep); err != nil {
		return nil, fmt.Errorf("разбор JSON Listen Notes: %w", err)
	}
	id := ep.UUID
	if id == "" {
		id = fallbackID
	}
	uploader := ep.Podcast
	if uploader == "" {
		uploader = "Listen Notes"
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       ep.Title,
		Description: ep.Description,
		Duration:    ep.AudioLength,
		Thumbnail:   ep.Thumbnail,
		Uploader:    uploader,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "listennotes",
	}
	if ep.Audio != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "audio", URL: ep.Audio,
			Ext: "mp3", Protocol: "https", HasVideo: false, HasAudio: true, Quality: 256,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("аудио Listen Notes %s не найдено", id)
	}
	return info, nil
}
