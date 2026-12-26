// Package nest — экстрактор Google Nest Camera video.nest.com (1-to-1 аналог yt_dlp/extractor/nest.py).
package nest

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

func (e *Extractor) Name() string { return "nest" }

func (e *Extractor) Domains() []string {
	return []string{"video.nest.com"}
}

var reNestID = regexp.MustCompile(`/(?:live|clip)/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reNestID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "nest"
	if m := reNestID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := fmt.Sprintf("https://webapi.camera.home.nest.com/api/cameras.get_with_public_token?token=%s", url.QueryEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Nest: %w", err)
	}
	return ParseCameraJSON(raw, id, u.String())
}

type nestCamera struct {
	Items []struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		HLSURL      string `json:"live_stream_url"`
		ClipURL     string `json:"clip_url"`
		IsStreaming bool   `json:"is_streaming"`
	} `json:"items"`
}

// ParseCameraJSON разбирает JSON-метаданные публичной камеры Nest.
func ParseCameraJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var c nestCamera
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		return nil, fmt.Errorf("разбор JSON Nest: %w", err)
	}
	if len(c.Items) == 0 {
		return nil, fmt.Errorf("камера Nest %s не найдена", id)
	}
	it := c.Items[0]
	var formats []model.Format
	if it.HLSURL != "" {
		formats = append(formats, model.Format{
			ID:       "nest-hls",
			URL:      it.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if it.ClipURL != "" {
		formats = append(formats, model.Format{
			ID:       "nest-mp4",
			URL:      it.ClipURL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("поток Nest %s не найден", id)
	}
	title := it.Name
	if title == "" {
		title = "Nest " + id
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: it.Description,
		IsLive:      it.IsStreaming,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "nest",
		Formats:     formats,
	}, nil
}
