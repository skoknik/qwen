// Package ccc — экстрактор Chaos Communication Congress media.ccc.de (1-to-1 аналог yt_dlp/extractor/ccc.py).
package ccc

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

func (e *Extractor) Name() string { return "ccc" }

func (e *Extractor) Domains() []string {
	return []string{"media.ccc.de", "streaming.media.ccc.de"}
}

var reCCCSlug = regexp.MustCompile(`/v/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCCCSlug.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reCCCSlug.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь slug media.ccc.de из %s", u)
	}
	slug := m[1]
	apiURL := "https://api.media.ccc.de/public/events/" + url.PathEscape(slug)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("CCC API: %w", err)
	}
	return ParseEventJSON(raw, slug, u.String())
}

type cccEvent struct {
	GUID        string   `json:"guid"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Length      int      `json:"length"`
	PosterURL   string   `json:"poster_url"`
	Persons     []string `json:"persons"`
	Recordings  []struct {
		RecordingURL string `json:"recording_url"`
		MimeType     string `json:"mime_type"`
		Width        int    `json:"width"`
		Height       int    `json:"height"`
		Language     string `json:"language"`
		HighQuality  bool   `json:"high_quality"`
	} `json:"recordings"`
}

// ParseEventJSON разбирает JSON api.media.ccc.de/public/events/<slug>.
func ParseEventJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var ev cccEvent
	if err := json.Unmarshal(data, &ev); err != nil {
		return nil, fmt.Errorf("разбор JSON CCC: %w", err)
	}
	id := ev.GUID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       ev.Title,
		Description: ev.Description,
		Uploader:    strings.Join(ev.Persons, ", "),
		Duration:    float64(ev.Length),
		Thumbnail:   ev.PosterURL,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "ccc",
	}
	for i, r := range ev.Recordings {
		if r.RecordingURL == "" {
			continue
		}
		ext := "mp4"
		hasVideo := true
		if strings.Contains(r.MimeType, "webm") {
			ext = "webm"
		} else if strings.Contains(r.MimeType, "audio/mpeg") {
			ext = "mp3"
			hasVideo = false
		} else if strings.Contains(r.MimeType, "audio/opus") {
			ext = "opus"
			hasVideo = false
		}
		q := 10000 + r.Height
		if !hasVideo {
			q = 128
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("ccc-%s-%d", ext, i),
			URL:      r.RecordingURL,
			Ext:      ext,
			Protocol: "https",
			Width:    r.Width,
			Height:   r.Height,
			HasVideo: hasVideo,
			HasAudio: true,
			Quality:  q,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("записи media.ccc.de %s не найдены", id)
	}
	return info, nil
}
