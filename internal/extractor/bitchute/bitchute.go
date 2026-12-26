// Package bitchute — экстрактор BitChute bitchute.com (1-to-1 аналог yt_dlp/extractor/bitchute.py).
package bitchute

import (
	"bytes"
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

func (e *Extractor) Name() string { return "bitchute" }

func (e *Extractor) Domains() []string {
	return []string{"bitchute.com", "old.bitchute.com"}
}

var reBitChuteID = regexp.MustCompile(`/(?:video|embed)/([a-zA-Z0-9_-]{8,})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBitChuteID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reBitChuteID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID BitChute из %s", u)
	}
	id := m[1]
	payload, _ := json.Marshal(map[string]string{"video_id": id})
	resp, err := opts.Client.PostJSON("https://api.bitchute.com/api/beta/video/media", bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("BitChute API: %w", err)
	}
	defer resp.Body.Close()
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("BitChute HTTP %d", resp.StatusCode)
	}
	return ParseMediaJSON(buf.Bytes(), id, u.String())
}

type bitchuteMedia struct {
	VideoID     string `json:"video_id"`
	VideoName   string `json:"video_name"`
	Description string `json:"description"`
	MediaURL    string `json:"media_url"`
	MediaType   string `json:"media_type"`
	Thumbnail   string `json:"thumbnail_url"`
}

// ParseMediaJSON разбирает JSON-ответ api.bitchute.com/api/beta/video/media.
func ParseMediaJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var m bitchuteMedia
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("разбор JSON BitChute: %w", err)
	}
	id := m.VideoID
	if id == "" {
		id = fallbackID
	}
	if m.MediaURL == "" {
		return nil, fmt.Errorf("media_url BitChute %s не найден", id)
	}
	title := m.VideoName
	if title == "" {
		title = "BitChute " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: m.Description,
		Thumbnail:   m.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "bitchute",
		Formats: []model.Format{{
			ID:       "mp4",
			URL:      m.MediaURL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		}},
	}, nil
}
