// Package showroomlive — экстрактор SHOWROOM Live (Япония) showroom-live.com (1-to-1 аналог yt_dlp/extractor/showroomlive.py).
package showroomlive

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

func (e *Extractor) Name() string { return "showroomlive" }

func (e *Extractor) Domains() []string {
	return []string{"showroom-live.com", "www.showroom-live.com"}
}

var reShowroomRoom = regexp.MustCompile(`^/(?:r/)?([a-zA-Z0-9_-]+)/?$`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reShowroomRoom.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reShowroomRoom.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь комнату SHOWROOM из %s", u)
	}
	apiURL := "https://www.showroom-live.com/api/live/streaming_url?room_id=" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("SHOWROOM API: %w", err)
	}
	return ParseStreamingJSON(raw, m[1], u.String())
}

type showroomStreaming struct {
	RoomName         string `json:"room_name"`
	StreamingURLList []struct {
		Label   string `json:"label"`
		Type    string `json:"type"`
		URL     string `json:"url"`
		Quality int    `json:"quality"`
	} `json:"streaming_url_list"`
}

// ParseStreamingJSON разбирает JSON стримов SHOWROOM Live API.
func ParseStreamingJSON(data []byte, roomID, pageURL string) (*model.VideoInfo, error) {
	var resp showroomStreaming
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON SHOWROOM: %w", err)
	}
	title := resp.RoomName
	if title == "" {
		title = "SHOWROOM " + roomID
	}
	info := &model.VideoInfo{
		ID:         roomID,
		Title:      title,
		Uploader:   title,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "showroomlive",
	}
	for i, s := range resp.StreamingURLList {
		if s.URL == "" {
			continue
		}
		id := s.Label
		if id == "" {
			id = fmt.Sprintf("stream-%d", i)
		}
		proto := "m3u8"
		manifest := s.URL
		if s.Type == "rtmp" {
			proto = "rtmp"
			manifest = ""
		}
		info.Formats = append(info.Formats, model.Format{
			ID: id, URL: s.URL, ManifestURL: manifest,
			Ext: "mp4", Protocol: proto, HasVideo: true, HasAudio: true, Quality: s.Quality,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("активные стримы SHOWROOM %s не найдены", roomID)
	}
	return info, nil
}
