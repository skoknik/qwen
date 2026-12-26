// Package deuxm — экстрактор 2M (Марокко) 2m.ma (1-to-1 аналог yt_dlp/extractor/deuxm.py).
package deuxm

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

func (e *Extractor) Name() string { return "deuxm" }

func (e *Extractor) Domains() []string {
	return []string{"2m.ma", "www.2m.ma"}
}

var reDeuxMID = regexp.MustCompile(`/(?:fr|ar)/(?:replay|sur-la-2|news)/[^/?#]+-(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reDeuxMID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reDeuxMID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID 2M из %s", u)
	}
	apiURL := "https://2m.ma/api/v1/videos/" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("2M API: %w", err)
	}
	return ParseVideoJSON(raw, m[1], u.String())
}

type deuxmResp struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Thumbnail   string  `json:"thumbnail"`
	Duration    float64 `json:"duration"`
	StreamURL   string  `json:"stream_url"`
	MP4URL      string  `json:"mp4_url"`
}

// ParseVideoJSON разбирает JSON 2m.ma/api/v1/videos/<id>.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var r deuxmResp
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON 2M: %w", err)
	}
	id := r.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       r.Title,
		Description: r.Description,
		Duration:    r.Duration,
		Thumbnail:   r.Thumbnail,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "deuxm",
	}
	if r.StreamURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "hls", URL: r.StreamURL, ManifestURL: r.StreamURL,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if r.MP4URL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "mp4", URL: r.MP4URL,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки 2M %s не найдены", id)
	}
	return info, nil
}
