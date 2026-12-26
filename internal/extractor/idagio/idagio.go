// Package idagio — экстрактор IDAGIO app.idagio.com (1-to-1 аналог yt_dlp/extractor/idagio.py).
package idagio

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

func (e *Extractor) Name() string { return "idagio" }

func (e *Extractor) Domains() []string {
	return []string{"app.idagio.com", "idagio.com", "www.idagio.com"}
}

var reIdagioID = regexp.MustCompile(`/(?:recordings|tracks|albums)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reIdagioID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "idagio"
	if m := reIdagioID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	apiURL := "https://api.idagio.com/v2.0/metadata/recordings/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("IDAGIO API: %w", err)
	}
	return ParseRecordingJSON(raw, id, u.String())
}

type idagioResp struct {
	Result struct {
		ID       string  `json:"id"`
		Title    string  `json:"title"`
		Artist   string  `json:"conductor"`
		Duration float64 `json:"duration"`
		ImageURL string  `json:"imageUrl"`
		Stream   string  `json:"streamUrl"`
	} `json:"result"`
}

// ParseRecordingJSON разбирает JSON записи IDAGIO.
func ParseRecordingJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var r idagioResp
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON IDAGIO: %w", err)
	}
	res := r.Result
	if res.Stream == "" {
		return nil, fmt.Errorf("аудиопоток IDAGIO %s не найден", id)
	}
	if res.ID != "" {
		id = res.ID
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      res.Title,
		Artist:     res.Artist,
		Duration:   res.Duration,
		Thumbnail:  res.ImageURL,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "idagio",
		Formats: []model.Format{{
			ID:       "idagio-flac",
			URL:      res.Stream,
			Ext:      "flac",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  1411,
		}},
	}, nil
}
