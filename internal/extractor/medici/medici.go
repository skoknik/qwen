// Package medici — экстрактор medici.tv (1-to-1 аналог yt_dlp/extractor/medici.py).
package medici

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

func (e *Extractor) Name() string { return "medici" }

func (e *Extractor) Domains() []string {
	return []string{"medici.tv", "www.medici.tv"}
}

var reMediciSlug = regexp.MustCompile(`/(?:en|fr|ru|es)/(?:concerts|operas|ballets|documentaries|masterclasses)/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reMediciSlug.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reMediciSlug.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь slug medici.tv из %s", u)
	}
	slug := m[1]
	apiURL := "https://www.medici.tv/api/v1/videos/" + slug
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("medici.tv API: %w", err)
	}
	return ParseVideoJSON(raw, slug, u.String())
}

type mediciResp struct {
	ID          json.Number `json:"id"`
	Title       string      `json:"nom"`
	Description string      `json:"description"`
	Duration    float64     `json:"duration"`
	Thumbnail   string      `json:"main_image"`
	URLHLS      string      `json:"url_hls"`
}

// ParseVideoJSON разбирает JSON концерта medici.tv.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp mediciResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON medici.tv: %w", err)
	}
	id := resp.ID.String()
	if id == "" {
		id = fallbackID
	}
	if resp.URLHLS == "" {
		return nil, fmt.Errorf("поток medici.tv %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       resp.Title,
		Description: resp.Description,
		Duration:    resp.Duration,
		Thumbnail:   resp.Thumbnail,
		Uploader:    "medici.tv",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "medici",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      resp.URLHLS,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
