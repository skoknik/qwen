// Package abematv — экстрактор ABEMA abema.tv (1-to-1 аналог yt_dlp/extractor/abematv.py).
package abematv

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

func (e *Extractor) Name() string { return "abematv" }

func (e *Extractor) Domains() []string {
	return []string{"abema.tv"}
}

var reAbemaPath = regexp.MustCompile(`/(?:video/episode|channels/[^/]+/slots)/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reAbemaPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reAbemaPath.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID ABEMA из %s", u)
	}
	id := m[1]
	apiURL := "https://api.abema.io/v1/video/programs/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("ABEMA API: %w", err)
	}
	return ParseProgramJSON(raw, id, u.String())
}

type abemaProgram struct {
	ID      string `json:"id"`
	Episode struct {
		Title   string `json:"title"`
		Content string `json:"content"`
	} `json:"episode"`
	Info struct {
		Duration int `json:"duration"`
	} `json:"info"`
	Playback struct {
		HLS  string `json:"hls"`
		DASH string `json:"dash"`
	} `json:"playback"`
}

// ParseProgramJSON разбирает JSON-ответ api.abema.io/v1/video/programs/<id>.
func ParseProgramJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var p abemaProgram
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("разбор JSON ABEMA: %w", err)
	}
	id := p.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       p.Episode.Title,
		Description: p.Episode.Content,
		Duration:    float64(p.Info.Duration),
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "abematv",
	}
	if p.Playback.HLS != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hls",
			URL:      p.Playback.HLS,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if p.Playback.DASH != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "dash",
			URL:      p.Playback.DASH,
			Ext:      "mp4",
			Protocol: "dash",
			HasVideo: true,
			HasAudio: true,
			Quality:  11000,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки ABEMA %s не найдены", id)
	}
	return info, nil
}
