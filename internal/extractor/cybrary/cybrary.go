// Package cybrary — экстрактор курсов Cybrary app.cybrary.it (1-to-1 аналог yt_dlp/extractor/cybrary.py).
package cybrary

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

func (e *Extractor) Name() string { return "cybrary" }

func (e *Extractor) Domains() []string {
	return []string{"cybrary.it", "www.cybrary.it", "app.cybrary.it"}
}

var reCybraryID = regexp.MustCompile(`/(?:video|browse/video)/([A-Za-z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCybraryID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reCybraryID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Cybrary из %s", u)
	}
	apiURL := "https://api.cybrary.it/v2/activities/" + url.PathEscape(m[1])
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Cybrary API: %w", err)
	}
	return ParseActivityJSON(raw, m[1], u.String())
}

type cybraryActivity struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	VideoURL    string  `json:"video_url"`
	HLSURL      string  `json:"hls_url"`
}

// ParseActivityJSON разбирает JSON урока Cybrary.
func ParseActivityJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var a cybraryActivity
	if err := json.Unmarshal(data, &a); err != nil {
		return nil, fmt.Errorf("разбор JSON Cybrary: %w", err)
	}
	id := a.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       a.Title,
		Description: a.Description,
		Duration:    a.Duration,
		Thumbnail:   a.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "cybrary",
	}
	if a.HLSURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "hls", URL: a.HLSURL, ManifestURL: a.HLSURL,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if a.VideoURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "mp4", URL: a.VideoURL,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("видеопотоки Cybrary %s не найдены", id)
	}
	return info, nil
}
