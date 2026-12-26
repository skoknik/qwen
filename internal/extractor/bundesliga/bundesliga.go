// Package bundesliga — экстрактор Bundesliga bundesliga.com (1-to-1 аналог yt_dlp/extractor/bundesliga.py).
package bundesliga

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

func (e *Extractor) Name() string { return "bundesliga" }

func (e *Extractor) Domains() []string {
	return []string{"bundesliga.com", "www.bundesliga.com"}
}

var reBLID = regexp.MustCompile(`/videos/([^/?#]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBLID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reBLID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Bundesliga из %s", u)
	}
	slug := m[1]
	apiURL := "https://www.bundesliga.com/api/v1/videos/" + url.PathEscape(slug)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Bundesliga API: %w", err)
	}
	return ParseVideoJSON(raw, slug, u.String())
}

type blResp struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	StreamURL   string  `json:"streamUrl"`
}

// ParseVideoJSON разбирает JSON видео Bundesliga.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp blResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Bundesliga: %w", err)
	}
	id := resp.ID
	if id == "" {
		id = fallbackID
	}
	if resp.StreamURL == "" {
		return nil, fmt.Errorf("поток Bundesliga %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       resp.Title,
		Description: resp.Description,
		Duration:    resp.Duration,
		Uploader:    "Bundesliga",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "bundesliga",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      resp.StreamURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
