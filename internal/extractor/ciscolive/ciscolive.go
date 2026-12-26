// Package ciscolive — экстрактор Cisco Live ciscolive.com (1-to-1 аналог yt_dlp/extractor/ciscolive.py).
package ciscolive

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

func (e *Extractor) Name() string { return "ciscolive" }

func (e *Extractor) Domains() []string {
	return []string{"ciscolive.com", "www.ciscolive.com"}
}

var reCiscoLiveID = regexp.MustCompile(`(?:/on-demand/on-demand-library\.html|session\.html).*?(?:search=|session/)([A-Za-z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCiscoLiveID.MatchString(u.String())
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reCiscoLiveID.FindStringSubmatch(u.String())
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID сессии Cisco Live из %s", u)
	}
	apiURL := "https://www.ciscolive.com/api/sessions/" + url.PathEscape(m[1])
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Cisco Live API: %w", err)
	}
	return ParseSessionJSON(raw, m[1], u.String())
}

type ciscoSession struct {
	SessionID   string  `json:"sessionID"`
	Title       string  `json:"title"`
	Abstract    string  `json:"abstract"`
	Duration    float64 `json:"duration"`
	Thumbnail   string  `json:"thumbnail"`
	HLSURL      string  `json:"hlsUrl"`
	MP4URL      string  `json:"mp4Url"`
	SpeakerName string  `json:"speaker"`
}

// ParseSessionJSON разбирает JSON сессии Cisco Live On-Demand.
func ParseSessionJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var s ciscoSession
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("разбор JSON Cisco Live: %w", err)
	}
	id := s.SessionID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       s.Title,
		Description: s.Abstract,
		Uploader:    s.SpeakerName,
		Duration:    s.Duration,
		Thumbnail:   s.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "ciscolive",
	}
	if s.HLSURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "hls", URL: s.HLSURL, ManifestURL: s.HLSURL,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if s.MP4URL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "mp4", URL: s.MP4URL,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Cisco Live %s не найдены", id)
	}
	return info, nil
}
