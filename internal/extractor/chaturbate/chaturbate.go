// Package chaturbate — экстрактор HLS-трансляций Chaturbate (1-to-1 аналог yt_dlp/extractor/chaturbate.py).
package chaturbate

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

func (e *Extractor) Name() string { return "chaturbate" }

func (e *Extractor) Domains() []string {
	return []string{"chaturbate.com", "www.chaturbate.com", "m.chaturbate.com"}
}

var reRoomSlug = regexp.MustCompile(`^/(?:p/|b/)?([A-Za-z0-9_-]+)/?$`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reRoomSlug.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reRoomSlug.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь имя комнаты Chaturbate из %s", u)
	}
	room := m[1]
	apiURL := "https://chaturbate.com/api/chatvideocontext/" + room + "/"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Chaturbate API: %w", err)
	}
	return ParseContextJSON(raw, room, u.String())
}

type cbContext struct {
	Broadcaster string `json:"broadcaster_username"`
	RoomTitle   string `json:"room_title"`
	RoomStatus  string `json:"room_status"`
	HLSSource   string `json:"hls_source"`
}

// ParseContextJSON разбирает JSON контекста видеопотока Chaturbate.
func ParseContextJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp cbContext
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Chaturbate: %w", err)
	}
	id := resp.Broadcaster
	if id == "" {
		id = fallbackID
	}
	if resp.HLSSource == "" {
		return nil, fmt.Errorf("HLS-поток Chaturbate %s не активен (%s)", id, resp.RoomStatus)
	}
	title := resp.RoomTitle
	if title == "" {
		title = id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   id,
		IsLive:     true,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "chaturbate",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      resp.HLSSource,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
