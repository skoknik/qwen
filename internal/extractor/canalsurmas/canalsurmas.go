// Package canalsurmas — экстрактор CanalSur Más (Андалусия) canalsurmas.es (1-to-1 аналог yt_dlp/extractor/canalsurmas.py).
package canalsurmas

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

func (e *Extractor) Name() string { return "canalsurmas" }

func (e *Extractor) Domains() []string {
	return []string{"canalsurmas.es", "www.canalsurmas.es"}
}

var reCanalSurID = regexp.MustCompile(`/videos/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCanalSurID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reCanalSurID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID CanalSur Más из %s", u)
	}
	apiURL := "https://www.canalsurmas.es/api/v1/videos/" + m[1]
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("CanalSur Más API: %w", err)
	}
	return ParseVideoJSON(raw, m[1], u.String())
}

type canalSurVideo struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Poster      string  `json:"poster"`
	Streams     []struct {
		Type string `json:"type"`
		URL  string `json:"url"`
	} `json:"streams"`
}

// ParseVideoJSON разбирает JSON canalsurmas.es/api/v1/videos/<id>.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var v canalSurVideo
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("разбор JSON CanalSur Más: %w", err)
	}
	id := v.ID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       v.Title,
		Description: v.Description,
		Duration:    v.Duration,
		Thumbnail:   v.Poster,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "canalsurmas",
	}
	for i, s := range v.Streams {
		if s.URL == "" {
			continue
		}
		proto := "m3u8"
		if s.Type == "mp4" {
			proto = "https"
		}
		info.Formats = append(info.Formats, model.Format{
			ID: fmt.Sprintf("canalsur-%d", i), URL: s.URL, ManifestURL: s.URL,
			Ext: "mp4", Protocol: proto, HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки CanalSur Más %s не найдены", id)
	}
	return info, nil
}
