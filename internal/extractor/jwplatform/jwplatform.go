// Package jwplatform — экстрактор JWPlatform / JWPlayer (1-to-1 аналог yt_dlp/extractor/jwplatform.py).
package jwplatform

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

func (e *Extractor) Name() string { return "jwplatform" }

func (e *Extractor) Domains() []string {
	return []string{"cdn.jwplayer.com", "content.jwplatform.com"}
}

var reMediaID = regexp.MustCompile(`^/(?:players|videos|previews|manifests|v2/media)/([A-Za-z0-9]{8})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMediaID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reMediaID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь media ID JWPlatform из %s", u)
	}
	id := m[1]
	raw, err := opts.Client.GetContext(ctx, "https://cdn.jwplayer.com/v2/media/"+id, nil)
	if err != nil {
		return nil, fmt.Errorf("JWPlatform v2 API: %w", err)
	}
	return ParseFeed(raw, id, u.String())
}

type jwFeed struct {
	Title    string `json:"title"`
	Playlist []struct {
		MediaID     string  `json:"mediaid"`
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Duration    float64 `json:"duration"`
		Image       string  `json:"image"`
		Sources     []struct {
			File   string `json:"file"`
			Type   string `json:"type"`
			Width  int    `json:"width"`
			Height int    `json:"height"`
			Label  string `json:"label"`
		} `json:"sources"`
	} `json:"playlist"`
}

// ParseFeed разбирает JSON ответа cdn.jwplayer.com/v2/media/{id}.
func ParseFeed(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var feed jwFeed
	if err := json.Unmarshal(data, &feed); err != nil {
		return nil, fmt.Errorf("разбор JSON JWPlatform: %w", err)
	}
	if len(feed.Playlist) == 0 {
		return nil, fmt.Errorf("пустой плейлист JWPlatform")
	}
	item := feed.Playlist[0]
	id := item.MediaID
	if id == "" {
		id = fallbackID
	}
	title := item.Title
	if title == "" {
		title = feed.Title
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: item.Description,
		Duration:    item.Duration,
		Thumbnail:   item.Image,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "jwplatform",
	}
	for i, s := range item.Sources {
		if s.File == "" {
			continue
		}
		proto := "https"
		ext := "mp4"
		if strings.Contains(s.Type, "mpegurl") || strings.HasSuffix(strings.ToLower(s.File), ".m3u8") {
			proto = "m3u8"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("%s-%d", proto, i),
			URL:      s.File,
			Ext:      ext,
			MIMEType: s.Type,
			Protocol: proto,
			Width:    s.Width,
			Height:   s.Height,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + s.Height,
			Label:    s.Label,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("источники JWPlatform не найдены")
	}
	return info, nil
}
