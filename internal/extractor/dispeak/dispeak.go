// Package dispeak — экстрактор Digitally Speaking dispeak.com (1-to-1 аналог yt_dlp/extractor/dispeak.py).
package dispeak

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

func (e *Extractor) Name() string { return "dispeak" }

func (e *Extractor) Domains() []string {
	return []string{"dispeak.com", "events.dispeak.com", "digitallyspeaking.com"}
}

var reDiSpeakID = regexp.MustCompile(`/video/([a-zA-Z0-9_-]+)|/event/[^/?#]+/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reDiSpeakID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "dispeak"
	if m := reDiSpeakID.FindStringSubmatch(u.Path); m != nil {
		if m[1] != "" {
			id = m[1]
		} else {
			id = m[2]
		}
	}
	apiURL := fmt.Sprintf("https://events.dispeak.com/api/sessions/%s.json", url.PathEscape(id))
	raw, err := extractor.DownloadWebpage(ctx, apiURL, opts, nil)
	if err != nil {
		return nil, fmt.Errorf("DiSpeak: %w", err)
	}
	return ParseSessionJSON(raw, id, u.String())
}

type dispeakSession struct {
	Title    string  `json:"title"`
	Speaker  string  `json:"speaker"`
	Duration float64 `json:"duration"`
	MP4URL   string  `json:"mp4_url"`
	HLSURL   string  `json:"hls_url"`
}

// ParseSessionJSON разбирает JSON-сессию конференции Digitally Speaking.
func ParseSessionJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var s dispeakSession
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		return nil, fmt.Errorf("разбор JSON DiSpeak: %w", err)
	}
	var formats []model.Format
	if s.HLSURL != "" {
		formats = append(formats, model.Format{
			ID:       "dispeak-hls",
			URL:      s.HLSURL,
			Ext:      "m3u8",
			Protocol: "m3u8_native",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if s.MP4URL != "" {
		formats = append(formats, model.Format{
			ID:       "dispeak-mp4",
			URL:      s.MP4URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки DiSpeak %s не найдены", id)
	}
	title := s.Title
	if title == "" {
		title = "DiSpeak " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   s.Speaker,
		Duration:   s.Duration,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "dispeak",
		Formats:    formats,
	}, nil
}
